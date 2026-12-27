package main

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"sync"
	"time"

	"github.com/cloudflare/cloudflare-go/v7"
	cfdns "github.com/cloudflare/cloudflare-go/v7/dns"
	"github.com/cloudflare/cloudflare-go/v7/zones"
	"github.com/miekg/dns"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/metric"
)

const (
	OpendnsHostname      = "myip.opendns.com."
	OpendnsNameserver    = "208.67.222.222"
	CloudflareNameserver = "1.0.0.1"
	Name                 = "github.com/pabrahamsson/cf-dyn-dns"
)

var (
	tracer            = otel.Tracer(Name)
	meter             = otel.Meter(Name)
	successCnt        metric.Int64Counter
	failureCnt        metric.Int64Counter
	dnsLookupDuration metric.Int64Histogram
	dnsUpdateDuration metric.Int64Histogram
)

type Lookup struct {
	host      string
	name      string
	ipAddress string
}

func (f Lookup) samesies(f2 Lookup) bool {
	return f.ipAddress == f2.ipAddress
}

func init() {
	var err error
	successCnt, err = meter.Int64Counter("dns.success",
		metric.WithDescription("The number of successful DNS requests"),
		metric.WithUnit("{success}"))
	if err != nil {
		panic(err)
	}
	failureCnt, err = meter.Int64Counter("dns.failure",
		metric.WithDescription("The number of failed DNS requests"),
		metric.WithUnit("{failure}"))
	if err != nil {
		panic(err)
	}
	dnsLookupDuration, err = meter.Int64Histogram("dns.lookup.duration",
		metric.WithDescription("The duration of dns lookup."),
		metric.WithUnit("ms"),
	)
	if err != nil {
		panic(err)
	}
	dnsUpdateDuration, err = meter.Int64Histogram("dns.update.duration",
		metric.WithDescription("The duration of dns update."),
		metric.WithUnit("ms"),
	)
	if err != nil {
		panic(err)
	}
}

func firstA(reply *dns.Msg) (string, error) {
	for _, rr := range reply.Answer {
		if a, ok := rr.(*dns.A); ok {
			return a.A.String(), nil
		}
	}
	return "", fmt.Errorf("no A record in reply (%s)", dns.RcodeToString[reply.Rcode])
}

func dnsQuery(ctx context.Context, lookup Lookup) (string, error) {
	ctx, span := tracer.Start(ctx, fmt.Sprintf("dnsQuery(%s@%s)", lookup.name, lookup.host))
	defer span.End()
	span.SetAttributes(
		attribute.String("Name", lookup.name),
		attribute.String("Server", lookup.host),
	)

	nameServer := fmt.Sprintf("%s:53", net.ParseIP(lookup.host).String())

	msg := new(dns.Msg)
	msg.SetQuestion(lookup.name, dns.TypeA)
	c := new(dns.Client)
	start := time.Now()
	reply, _, err := c.ExchangeContext(ctx, msg, nameServer)
	dnsLookupDuration.Record(ctx, time.Since(start).Milliseconds())
	if err != nil {
		return "", fmt.Errorf("query %s@%s: %w", lookup.name, lookup.host, err)
	}

	ip, err := firstA(reply)
	if err != nil {
		return "", fmt.Errorf("query %s@%s: %w", lookup.name, lookup.host, err)
	}
	span.SetAttributes(attribute.String("Result", ip))
	return ip, nil
}

func ipLookup(ctx context.Context, dnsLookup *Lookup, hostLookup *Lookup) error {
	ctx, span := tracer.Start(ctx, fmt.Sprintf("ipLookup(%s)", dnsLookup.name))
	defer span.End()

	var dnsErr, hostErr error
	var wg sync.WaitGroup
	wg.Go(func() { dnsLookup.ipAddress, dnsErr = dnsQuery(ctx, *dnsLookup) })
	wg.Go(func() { hostLookup.ipAddress, hostErr = dnsQuery(ctx, *hostLookup) })
	wg.Wait()

	return errors.Join(dnsErr, hostErr)
}

func updateDNSRecord(ctx context.Context, dnsName, newIPAddress string) error {
	ctx, span := tracer.Start(ctx, fmt.Sprintf("updateDnsRecord(%s)", newIPAddress))
	defer span.End()
	span.SetAttributes(
		attribute.String("Name", dnsName),
		attribute.String("Value", newIPAddress),
	)

	start := time.Now()
	client := cloudflare.NewClient()

	zones, err := client.Zones.List(ctx, zones.ZoneListParams{})
	if err != nil {
		return err
	}
	if len(zones.Result) != 1 {
		return fmt.Errorf("unexpected number of zones found: %v", zones.Result)
	}
	zoneID := zones.Result[0].ID
	name := cfdns.RecordListParamsName{
		Exact: cloudflare.F(dnsName),
	}
	recs, err := client.DNS.Records.List(ctx, cfdns.RecordListParams{
		ZoneID: cloudflare.F(zoneID),
		Name:   cloudflare.F(name),
		Type:   cloudflare.F(cfdns.RecordListParamsTypeA),
	})
	if err != nil {
		return err
	}
	if len(recs.Result) != 1 {
		return fmt.Errorf("unexpected number of records found: %v", recs.Result)
	}
	// Public DNS can differ from the record: stale caches, or a proxied record.
	if recs.Result[0].Content == newIPAddress {
		log.Info().Msgf("record already set to %s", newIPAddress)
		return nil
	}
	recordID := recs.Result[0].ID
	_, err = client.DNS.Records.Edit(ctx, recordID, cfdns.RecordEditParams{
		ZoneID: cloudflare.F(zoneID),
		Body: cfdns.ARecordParam{
			Name:    cloudflare.F(dnsName),
			Type:    cloudflare.F(cfdns.ARecordTypeA),
			Content: cloudflare.F(newIPAddress),
		},
	})
	duration := time.Since(start)
	dnsUpdateDuration.Record(ctx, duration.Milliseconds())
	if err != nil {
		return err
	}

	log.Info().Msgf("Found new ip address, dns updated to %s", newIPAddress)

	return nil
}

func serveMetrics() {
	log.Printf("serving metrics at localhost:2223/metrics")
	http.Handle("/metrics", promhttp.Handler())
	err := http.ListenAndServe(":2223", nil) //nolint:gosec
	if err != nil {
		log.Error().Msgf("error serving http: %v", err)
		return
	}
}

func main() {
	zerolog.SetGlobalLevel(zerolog.InfoLevel)
	log.Info().Msg("Schtarrrting!!!")
	if err := run(); err != nil {
		log.Fatal().Msg(err.Error())
	}
}

func check(ctx context.Context, dnsName string) (err error) {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	ctx, span := tracer.Start(ctx, "main")
	defer func() {
		if err != nil {
			span.RecordError(err)
			span.SetStatus(codes.Error, err.Error())
		}
		span.End()
	}()

	dnsLookup := Lookup{
		host: CloudflareNameserver,
		name: fmt.Sprintf("%s.", dnsName),
	}
	hostLookup := Lookup{
		host: OpendnsNameserver,
		name: OpendnsHostname,
	}

	if err := ipLookup(ctx, &dnsLookup, &hostLookup); err != nil {
		failureCnt.Add(ctx, 1, metric.WithAttributes(attribute.String("operation", "lookup")))
		return fmt.Errorf("failed to lookup ip addresses: %w", err)
	}

	if !dnsLookup.samesies(hostLookup) {
		if err := updateDNSRecord(ctx, dnsName, hostLookup.ipAddress); err != nil {
			failureCnt.Add(ctx, 1, metric.WithAttributes(attribute.String("operation", "update")))
			return fmt.Errorf("failed to update DNS record: %w", err)
		}
		return nil
	}

	successValueAttr := attribute.Int("success.value", 1)
	span.SetAttributes(successValueAttr)
	successCnt.Add(ctx, 1, metric.WithAttributes(successValueAttr))
	log.Info().Msgf("samesies, %s", dnsLookup.ipAddress)
	return nil
}

func run() (err error) {
	_, ok := os.LookupEnv("CLOUDFLARE_API_TOKEN")
	if !ok {
		return fmt.Errorf("CLOUDFLARE_API_TOKEN is not set")
	}
	dnsName, ok := os.LookupEnv("CLOUDFLARE_DNS_RECORD")
	if !ok {
		return fmt.Errorf("CLOUDFLARE_DNS_RECORD is not set")
	}

	// Setup OpenTelemetry.
	otelShutdown, err := setupOTelSDK(context.Background())
	if err != nil {
		return err
	}
	// Handle shutdown properly so nothing leaks.
	defer func() {
		err = errors.Join(err, otelShutdown(context.Background()))
	}()

	// Start the prometheus HTTP server and pass the exporter Collector to it.
	go serveMetrics()

	// Initialize the failure count
	for _, op := range []string{"lookup", "update"} {
		failureCnt.Add(context.Background(), 0, metric.WithAttributes(attribute.String("operation", op)))
	}

	for {
		if err := check(context.Background(), dnsName); err != nil {
			log.Error().Err(err).Msg("check failed, trying again next cycle")
		}
		time.Sleep(time.Second * 120)
	}
}
