# Kafka Integration for eGov HRMS

This package provides production-ready Kafka producer and consumer implementations for the eGov HRMS system using the Shopify Sarama library.

## Overview

The Kafka integration includes:
- **Producer**: Publishes messages to Kafka topics with retry logic and error handling
- **Consumer**: Consumes messages from Kafka topics with graceful shutdown and message handlers

## Features

### Producer Features
- ✅ Idempotent producer for exactly-once semantics
- ✅ Automatic retry with configurable max retries
- ✅ Multiple compression algorithms (snappy, gzip, lz4, zstd)
- ✅ Context-aware publishing with timeout handling
- ✅ Message metadata and headers support
- ✅ Graceful shutdown with timeout
- ✅ Thread-safe operations
- ✅ Comprehensive logging

### Consumer Features
- ✅ Consumer group support for horizontal scaling
- ✅ Automatic offset management
- ✅ Pluggable message handlers via RegisterHandler
- ✅ Session rebalancing and heartbeat management
- ✅ Context-aware message processing
- ✅ Graceful shutdown with cleanup
- ✅ Error monitoring and logging
- ✅ Default handlers for common message types

## Usage

### Creating a Producer

```go
import (
    "context"
    "hrms/internal/config"
    "hrms/internal/kafka"
)

// Load configuration
cfg, err := config.LoadConfig()
if err != nil {
    log.Fatal(err)
}

// Create producer
producer, err := kafka.NewProducer(cfg)
if err != nil {
    log.Fatal(err)
}
defer producer.Close()

// Publish a message
ctx := context.Background()
message := map[string]string{
    "key": "value",
}

err = producer.Publish(ctx, "my-topic", message)
if err != nil {
    log.Error("Failed to publish message:", err)
}

// Publish with partition key for ordering
err = producer.PublishWithKey(ctx, "my-topic", "partition-key", message)
```

### Creating a Consumer

```go
import (
    "context"
    "hrms/internal/config"
    "hrms/internal/kafka"
)

// Load configuration
cfg, err := config.LoadConfig()
if err != nil {
    log.Fatal(err)
}

// Create consumer
consumer, err := kafka.NewConsumer(cfg)
if err != nil {
    log.Fatal(err)
}

// Register message handlers
consumer.RegisterHandler(cfg.Kafka.Topics.HRMSUpdate, kafka.DefaultEmployeeUpdateHandler)
consumer.RegisterHandler(cfg.Kafka.Topics.EmailNotification, kafka.DefaultEmailNotificationHandler)

// Start consuming
ctx, cancel := context.WithCancel(context.Background())
defer cancel()

err = consumer.Start(ctx)
if err != nil {
    log.Fatal(err)
}

// Wait for shutdown signal
// ... (signal handling code)

// Graceful shutdown
consumer.Stop()
```

### Custom Message Handlers

You can create custom message handlers by implementing the `MessageHandler` function type:

```go
import (
    "context"
    "encoding/json"
    "github.com/Shopify/sarama"
    "hrms/internal/kafka"
    "hrms/internal/models"
    log "github.com/sirupsen/logrus"
)

func CustomEmployeeHandler(ctx context.Context, message *sarama.ConsumerMessage) error {
    var req models.EmployeeRequest

    if err := json.Unmarshal(message.Value, &req); err != nil {
        log.WithError(err).Error("Failed to unmarshal employee request")
        return err
    }

    // Custom processing logic
    for _, emp := range req.Employees {
        log.WithFields(log.Fields{
            "uuid": emp.UUID,
            "code": emp.Code,
        }).Info("Processing employee")

        // Your business logic here
        // e.g., save to database, send notifications, etc.
    }

    return nil
}

// Register the custom handler
consumer.RegisterHandler(cfg.Kafka.Topics.HRMSUpdate, CustomEmployeeHandler)
```

### Integration with Services

Example of integrating Kafka consumer with employee service:

```go
// Create employee service
employeeService := service.NewEmployeeService(
    repository,
    userService,
    idGenService,
    mdmsService,
    producer,
    cfg,
)

// Create custom handler that uses the service
employeeHandler := func(ctx context.Context, message *sarama.ConsumerMessage) error {
    var req models.EmployeeRequest

    if err := json.Unmarshal(message.Value, &req); err != nil {
        return fmt.Errorf("unmarshal failed: %w", err)
    }

    // Use the employee service to process the update
    _, err := employeeService.Update(ctx, &req)
    if err != nil {
        return fmt.Errorf("employee update failed: %w", err)
    }

    return nil
}

consumer.RegisterHandler(cfg.Kafka.Topics.HRMSUpdate, employeeHandler)
```

## Configuration

Configure Kafka settings in your `config.yaml` or via environment variables:

```yaml
kafka:
  bootstrap_servers: "localhost:9092"
  consumer_group: "employee-group1"
  topics:
    save_employee: "save-hrms-employee"
    update_employee: "update-hrms-employee"
    hrms_update: "egov-hrms-update"
    sms_notification: "egov.core.notification.sms"
    email_notification: "hrms-send-email-notification"
  producer:
    max_retries: 3
    required_acks: 1
    compression: "snappy"  # Options: none, snappy, gzip, lz4, zstd
  consumer:
    session_timeout: 10000  # milliseconds
    auto_commit: true
```

Environment variables (use uppercase with underscores):
```bash
export KAFKA_BOOTSTRAP_SERVERS="kafka:9092"
export KAFKA_CONSUMER_GROUP="employee-group1"
export KAFKA_PRODUCER_COMPRESSION="snappy"
```

## Graceful Shutdown

Both producer and consumer support graceful shutdown:

```go
import (
    "context"
    "os"
    "os/signal"
    "syscall"
)

func main() {
    // Create producer and consumer
    producer, _ := kafka.NewProducer(cfg)
    consumer, _ := kafka.NewConsumer(cfg)

    // Setup signal handling
    sigterm := make(chan os.Signal, 1)
    signal.Notify(sigterm, syscall.SIGINT, syscall.SIGTERM)

    // Start consumer in goroutine
    ctx, cancel := context.WithCancel(context.Background())
    go func() {
        if err := consumer.Start(ctx); err != nil {
            log.Fatal(err)
        }
    }()

    // Wait for termination signal
    <-sigterm
    log.Info("Shutdown signal received")

    // Cancel context to stop consumer
    cancel()

    // Graceful shutdown
    consumer.Stop()
    producer.Close()

    log.Info("Shutdown complete")
}
```

## Error Handling

### Producer Errors
- Messages that fail to publish after max retries will return an error
- Network errors are automatically retried
- Timeout errors occur if publishing takes longer than 30 seconds

### Consumer Errors
- Failed message processing is logged but does not stop the consumer
- Consider implementing a dead letter queue for failed messages
- Consumer errors are monitored via a dedicated error channel

## Performance Tuning

### Producer
- **Compression**: Use `snappy` for best balance of speed and compression
- **Batch Size**: Increase for higher throughput (configured in Sarama)
- **Retries**: Set to 3-5 for production environments

### Consumer
- **Session Timeout**: Increase for slow processing (default: 10s)
- **Max Processing Time**: Set based on your handler complexity (default: 60s)
- **Consumer Group**: Use multiple instances for parallel processing

## Monitoring and Logging

All operations are logged using structured logging with logrus:

```go
log.WithFields(log.Fields{
    "topic":     "employee-topic",
    "partition": 0,
    "offset":    12345,
}).Info("Message processed")
```

Key metrics to monitor:
- Message processing time
- Failed message count
- Consumer lag
- Rebalance frequency

## Testing

Example test for custom handler:

```go
func TestCustomHandler(t *testing.T) {
    message := &sarama.ConsumerMessage{
        Topic:     "test-topic",
        Partition: 0,
        Offset:    1,
        Value:     []byte(`{"RequestInfo":{},"Employees":[{"uuid":"123"}]}`),
    }

    ctx := context.Background()
    err := CustomEmployeeHandler(ctx, message)

    assert.NoError(t, err)
}
```

## Best Practices

1. **Always close producers**: Use `defer producer.Close()`
2. **Use contexts**: Pass context for cancellation support
3. **Handle errors**: Don't ignore errors from Publish/Start
4. **Register handlers before Start**: Set up all handlers before starting consumer
5. **Graceful shutdown**: Always call Stop() on consumers
6. **Monitor consumer lag**: Use Kafka monitoring tools
7. **Use consumer groups**: For horizontal scaling and fault tolerance
8. **Implement idempotency**: Message handlers should be idempotent

## Troubleshooting

### Producer Issues
- **Connection errors**: Check Kafka broker connectivity
- **Timeout errors**: Increase network timeout or check broker health
- **Message too large**: Reduce message size or increase `max.message.bytes`

### Consumer Issues
- **Rebalancing loops**: Check session timeout and heartbeat interval
- **Slow processing**: Increase `MaxProcessingTime` or optimize handlers
- **Offset errors**: Verify consumer group and topic configuration

## Dependencies

- `github.com/Shopify/sarama` - Kafka client library
- `github.com/sirupsen/logrus` - Structured logging

## License

Part of the eGov HRMS system.
