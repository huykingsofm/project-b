package frames

import (
	"errors"
	"fmt"

	"google.golang.org/protobuf/encoding/protowire"
	"google.golang.org/protobuf/proto"

	"github.com/huykingsofm/project-b/platform/runtime/delivery"
	transportv1 "github.com/huykingsofm/project-b/proto/transport/v1"
)

// batchFieldNumber is the number of the field batch of transportv1.ServerFrame, which holds an
// EventBatch.
const batchFieldNumber = 5

// AppendServerFrame appends to dst the ServerFrame that the frame of the delivery is, and returns
// it. It fails for a frame that the protocol has no message for.
//
// A TickFrame is not made by the library: the blocks are already the bytes of the events, made once
// for everyone who subscribes to their channels, so the frame is the header of the connection (the
// engine, the tick and the generation) and then the blocks as they are. They are a valid
// EventBatch because the entries of a block are whole fields of it.
func AppendServerFrame(dst []byte, frame delivery.Frame) ([]byte, error) {
	switch f := frame.(type) {
	case delivery.TickFrame:
		return appendTickFrame(dst, f)
	case delivery.SubscribedFrame:
		return appendMessage(dst, &transportv1.ServerFrame{
			Body: &transportv1.ServerFrame_Subscribed{Subscribed: &transportv1.Subscribed{
				EngineId: uint64(f.Engine), Generation: f.Generation,
			}},
		})
	case delivery.UnsubscribedFrame:
		return appendMessage(dst, &transportv1.ServerFrame{
			Body: &transportv1.ServerFrame_Unsubscribed{Unsubscribed: &transportv1.Unsubscribed{
				EngineId: uint64(f.Engine),
			}},
		})
	case delivery.StateReadyFrame:
		return appendMessage(dst, &transportv1.ServerFrame{
			Body: &transportv1.ServerFrame_State{State: &transportv1.StateResponse{
				EngineId: uint64(f.Engine), Generation: f.Generation, Tick: f.Tick, View: f.View,
			}},
		})
	case delivery.StateRefusedFrame:
		return appendMessage(dst, &transportv1.ServerFrame{
			Body: &transportv1.ServerFrame_StateRefusal{StateRefusal: &transportv1.StateRefusal{
				EngineId: uint64(f.Engine), Generation: f.Generation,
				Reason: refusalReasonOf(f.Reason),
			}},
		})
	}
	return dst, fmt.Errorf("frames: no message for the frame %T", frame)
}

func appendTickFrame(dst []byte, tickFrame delivery.TickFrame) ([]byte, error) {
	header, err := proto.Marshal(&transportv1.EventBatch{
		EngineId: uint64(tickFrame.Engine), Tick: tickFrame.Tick, Generation: tickFrame.Generation,
	})
	if err != nil {
		return dst, err
	}
	size := len(header)
	for _, block := range tickFrame.Blocks {
		size += block.Size()
	}
	dst = protowire.AppendTag(dst, batchFieldNumber, protowire.BytesType)
	dst = protowire.AppendVarint(dst, uint64(size))
	dst = append(dst, header...)
	for _, block := range tickFrame.Blocks {
		dst = block.AppendTo(dst)
	}
	return dst, nil
}

func appendMessage(dst []byte, message proto.Message) ([]byte, error) {
	return proto.MarshalOptions{}.MarshalAppend(dst, message)
}

// refusalReasonOf is the reason of a refused request for a state, in the words of the protocol.
func refusalReasonOf(reason error) transportv1.StateRefusalReason {
	switch {
	case errors.Is(reason, delivery.ErrStaleGeneration):
		return transportv1.StateRefusalReason_STATE_REFUSAL_REASON_STALE_GENERATION
	case errors.Is(reason, delivery.ErrTooFarAhead):
		return transportv1.StateRefusalReason_STATE_REFUSAL_REASON_TOO_FAR_AHEAD
	case errors.Is(reason, delivery.ErrStateTimedOut):
		return transportv1.StateRefusalReason_STATE_REFUSAL_REASON_TIMED_OUT
	case errors.Is(reason, delivery.ErrStateNotMade):
		return transportv1.StateRefusalReason_STATE_REFUSAL_REASON_NOT_MADE
	}
	return transportv1.StateRefusalReason_STATE_REFUSAL_REASON_UNSPECIFIED
}
