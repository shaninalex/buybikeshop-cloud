package messaging

import (
	"context"
	"errors"
	"fmt"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
)

const confirmTimeout = 10 * time.Second

// ErrUnroutable means that no queue is bound for the event, so the broker dropped it.
var ErrUnroutable = errors.New("messaging: no queue is bound for the event")

// confirmChannel publishes one message at a time and waits for the broker to
// confirm it. It is not safe for concurrent use.
type confirmChannel struct {
	ch      *amqp.Channel
	returns chan amqp.Return
}

func openConfirmChannel(conn *amqp.Connection) (*confirmChannel, error) {
	ch, err := conn.Channel()
	if err != nil {
		return nil, fmt.Errorf("messaging: open channel: %w", err)
	}
	if err := ch.Confirm(false); err != nil {
		return nil, errors.Join(fmt.Errorf("messaging: enable confirms: %w", err), ch.Close())
	}
	return &confirmChannel{ch: ch, returns: ch.NotifyReturn(make(chan amqp.Return, 1))}, nil
}

// publish leaves the channel unusable on any error except ErrUnroutable: a late
// confirm or return would be taken for the answer to the next message.
func (c *confirmChannel) publish(ctx context.Context, exchange, key string, msg amqp.Publishing) error {
	ctx, cancel := context.WithTimeout(ctx, confirmTimeout)
	defer cancel()

	confirm, err := c.ch.PublishWithDeferredConfirmWithContext(ctx, exchange, key, true, false, msg)
	if err != nil {
		return fmt.Errorf("messaging: publish: %w", err)
	}
	acked, err := confirm.WaitContext(ctx)
	if err != nil {
		return fmt.Errorf("messaging: wait for confirm: %w", err)
	}
	if !acked {
		return errors.New("messaging: broker did not confirm the message")
	}

	// The broker sends the return before the confirm.
	select {
	case _, ok := <-c.returns:
		if ok {
			return ErrUnroutable
		}
	default:
	}
	return nil
}
