package ui

import (
	"context"
	"errors"
	"net"

	"nearmitra-windows-app/core/resource"
	"nearmitra-windows-app/transports/lan/transfer"
)

type batteryReply struct {
	data map[string]interface{}
	err  error
}

// The existing read runs once in the phone provider goroutine. Only its lazy
// completion crosses the owner port, leaving raw data/errors in this adapter.
func workspacePhoneProvider(read func(context.Context, string) (map[string]interface{}, error)) func(context.Context, string) resource.PhoneBatteryCompletion {
	return func(ctx context.Context, route string) resource.PhoneBatteryCompletion {
		data, err := read(ctx, route)
		return workspaceBatteryCompletion(batteryReply{data: data, err: err})
	}
}

func workspaceBatteryCompletion(reply batteryReply) resource.PhoneBatteryCompletion {
	return func(ctx context.Context) resource.PhoneBatteryReply { return workspaceBatteryReply(ctx, reply) }
}

func workspaceBatteryReply(ctx context.Context, reply batteryReply) resource.PhoneBatteryReply {
	if reply.err != nil {
		var telemetry *transfer.TelemetryError
		var network net.Error
		facts := resource.PhoneBatteryReply{Failed: true}
		switch {
		case errors.Is(ctx.Err(), context.DeadlineExceeded), errors.Is(reply.err, context.DeadlineExceeded), errors.As(reply.err, &network) && network.Timeout():
			facts.TimedOut = true
		case errors.As(reply.err, &telemetry):
			kind := telemetry.Kind
			facts.ReportedStatus = &kind
		}
		return facts
	}
	battery, ok := reply.data["battery"].(map[string]interface{})
	facts := resource.PhoneBatteryReply{BatteryPresent: ok}
	if !ok {
		return facts
	}
	level, ok := battery["level"].(float64)
	if ok {
		facts.Level = &level
	}
	facts.Charging, _ = battery["charging"].(bool)
	return facts
}
