# RelayNet Messaging Core

[![License](https://img.shields.io/badge/License-Apache%202.0-blue.svg)](https://opensource.org/licenses/Apache-2.0)
[![Go Report Card](https://goreportcard.com/badge/github.com/RelayNetIO/relaynet-messaging-core)](https://goreportcard.com/report/github.com/RelayNetIO/relaynet-messaging-core)

> Enterprise-grade messaging infrastructure. 10M+ messages per second. Sub-50ms P99 latency. Private deployment.

## Overview

RelayNet Messaging Core is the foundational protocol implementation for distributed messaging systems. Built for teams who demand control, reliability, and uncompromising scale.

### Key Capabilities

- **Extreme Throughput**: 10.5M+ messages per second
- **Predictable Latency**: Sub-50ms P99 in production
- **Multi-Region**: Native cross-region replication
- **Protocol Unification**: Single layer for all messaging patterns
- **Private First**: Deploy entirely within your infrastructure

## Quick Start

```bash
go get github.com/RelayNetIO/relaynet-messaging-core
```

```go
package main

import (
    "context"
    "log"
    
    "github.com/RelayNetIO/relaynet-messaging-core/client"
)

func main() {
    ctx := context.Background()
    
    // Connect to RelayNet cluster
    conn, err := client.Connect(ctx, "relaynet://localhost:7423")
    if err != nil {
        log.Fatal(err)
    }
    defer conn.Close()
    
    // Publish message
    err = conn.Publish(ctx, "events.order.created", []byte(`{"order_id": "12345"}`))
    if err != nil {
        log.Fatal(err)
    }
}
```

## Architecture

```
┌─────────────────────────────────────────────────────────────┐
│                     Application Layer                        │
├─────────────────────────────────────────────────────────────┤
│  Pub/Sub    │   Queue    │   Stream    │   Request/Reply   │
├─────────────────────────────────────────────────────────────┤
│                    Protocol Adapter                          │
├─────────────────────────────────────────────────────────────┤
│                    Message Router                            │
├─────────────────────────────────────────────────────────────┤
│  Memory Queue  │  Persistent Store  │  Replication Engine │
├─────────────────────────────────────────────────────────────┤
│                    Transport Layer                           │
│         TCP        │        TLS        │      QUIC         │
└─────────────────────────────────────────────────────────────┘
```

## Features

### Message Patterns
- **Publish/Subscribe**: Fan-out to unlimited consumers
- **Work Queues**: Distribute tasks among workers
- **Event Streaming**: Ordered, replayable event logs
- **Request/Reply**: Synchronous RPC over messaging

### Enterprise Features
- **Exactly-Once Delivery**: Guaranteed message processing
- **Dead Letter Queues**: Handle failed message processing
- **Message Ordering**: FIFO per partition
- **Priority Queues**: Business-critical message handling
- **Schema Registry**: Versioned message schemas

### Operations
- **Metrics**: Prometheus-compatible instrumentation
- **Tracing**: OpenTelemetry distributed tracing
- **Health Checks**: Kubernetes-ready probes
- **Dynamic Configuration**: Runtime parameter updates

## Performance

Benchmarked on AWS c6i.2xlarge instances:

| Metric | Value |
|--------|-------|
| Throughput | 10.5M msgs/sec |
| P50 Latency | 12ms |
| P99 Latency | 47ms |
| P99.9 Latency | 89ms |

[View detailed benchmarks →](https://github.com/RelayNetIO/relaynet-benchmarks)

## Deployment

### Docker

```bash
docker run -d \
  -p 7423:7423 \
  -v relaynet-data:/data \
  relaynet/messaging-core:latest
```

### Kubernetes

```bash
kubectl apply -f https://raw.githubusercontent.com/RelayNetIO/relaynet-operator/main/config/samples/relaynet_v1_cluster.yaml
```

## Documentation

- [Architecture Deep Dive](https://relaynet.io/docs/architecture)
- [Deployment Guide](https://relaynet.io/docs/deployment)
- [API Reference](https://relaynet.io/docs/api)
- [Operations Manual](https://relaynet.io/docs/operations)

## Contributing

We welcome contributions! Please see [CONTRIBUTING.md](CONTRIBUTING.md) for guidelines.

## License

Apache 2.0 - See [LICENSE](LICENSE) for details.

## Enterprise Support

- **Documentation**: https://relaynet.io/docs
- **Issues**: [GitHub Issues](https://github.com/RelayNetIO/relaynet-messaging-core/issues)
- **Email**: support@relaynet.io

---

**Built for infrastructure teams that refuse to compromise.**
