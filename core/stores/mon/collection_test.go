package mon

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/zeromicro/go-zero/core/breaker"
	"github.com/zeromicro/go-zero/core/logx/logtest"
	"github.com/zeromicro/go-zero/core/stringx"
	"github.com/zeromicro/go-zero/core/timex"
	"github.com/zeromicro/go-zero/core/trace/tracetest"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
	"go.opentelemetry.io/otel/codes"
	"go.uber.org/mock/gomock"
)

var errDummy = errors.New("dummy")

func TestKeepPromise_accept(t *testing.T) {
	p := new(mockPromise)
	kp := keepablePromise{
		promise: p,
		log:     func(error) {},
	}
	assert.Nil(t, kp.accept(nil))
	assert.Equal(t, ErrNotFound, kp.accept(ErrNotFound))
}

func TestKeepPromise_keep(t *testing.T) {
	tests := []struct {
		err      error
		accepted bool
		reason   string
	}{
		{
			err:      nil,
			accepted: true,
			reason:   "",
		},
		{
			err:      ErrNotFound,
			accepted: true,
			reason:   "",
		},
		{
			err:      errors.New("any"),
			accepted: false,
			reason:   "any",
		},
	}

	for _, test := range tests {
		t.Run(stringx.RandId(), func(t *testing.T) {
			p := new(mockPromise)
			kp := keepablePromise{
				promise: p,
				log:     func(error) {},
			}
			assert.Equal(t, test.err, kp.keep(test.err))
			assert.Equal(t, test.accepted, p.accepted)
			assert.Equal(t, test.reason, p.reason)
		})
	}
}

func TestNewCollection(t *testing.T) {
	_ = newCollection(&mongo.Collection{}, breaker.GetBreaker("localhost"))
}

func TestCollection_Aggregate(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockCollection := NewMockmonCollection(ctrl)
	mockCollection.EXPECT().Aggregate(gomock.Any(), gomock.Any(), gomock.Any()).Return(&mongo.Cursor{}, nil)
	c := newTestCollection(mockCollection, breaker.GetBreaker("localhost"))
	_, err := c.Aggregate(context.Background(), []interface{}{}, options.Aggregate())
	assert.Nil(t, err)
}

func TestCollection_BulkWrite(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockCollection := NewMockmonCollection(ctrl)
	mockCollection.EXPECT().BulkWrite(gomock.Any(), gomock.Any(), gomock.Any()).Return(&mongo.BulkWriteResult{}, nil)
	c := newTestCollection(mockCollection, breaker.GetBreaker("localhost"))
	_, err := c.BulkWrite(context.Background(), []mongo.WriteModel{
		mongo.NewInsertOneModel().SetDocument(bson.D{{Key: "foo", Value: 1}}),
	})
	assert.Nil(t, err)
	c.brk = new(dropBreaker)
	_, err = c.BulkWrite(context.Background(), []mongo.WriteModel{
		mongo.NewInsertOneModel().SetDocument(bson.D{{Key: "foo", Value: 1}}),
	})
	assert.Equal(t, errDummy, err)
}

func TestCollection_CountDocuments(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockCollection := NewMockmonCollection(ctrl)
	mockCollection.EXPECT().CountDocuments(gomock.Any(), gomock.Any(), gomock.Any()).Return(int64(0), nil)
	c := newTestCollection(mockCollection, breaker.GetBreaker("localhost"))
	res, err := c.CountDocuments(context.Background(), bson.D{})
	assert.Nil(t, err)
	assert.Equal(t, int64(0), res)
	c.brk = new(dropBreaker)
	_, err = c.CountDocuments(context.Background(), bson.D{{Key: "foo", Value: 1}})
	assert.Equal(t, errDummy, err)
}

func TestDecoratedCollection_DeleteMany(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockCollection := NewMockmonCollection(ctrl)
	mockCollection.EXPECT().DeleteMany(gomock.Any(), gomock.Any(), gomock.Any()).Return(&mongo.DeleteResult{}, nil)
	c := newTestCollection(mockCollection, breaker.GetBreaker("localhost"))
	_, err := c.DeleteMany(context.Background(), bson.D{})
	assert.Nil(t, err)
	c.brk = new(dropBreaker)
	_, err = c.DeleteMany(context.Background(), bson.D{{Key: "foo", Value: 1}})
	assert.Equal(t, errDummy, err)
}

func TestCollection_Distinct(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockCollection := NewMockmonCollection(ctrl)
	mockCollection.EXPECT().Distinct(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).Return(&mongo.DistinctResult{})
	c := newTestCollection(mockCollection, breaker.GetBreaker("localhost"))
	_, err := c.Distinct(context.Background(), "foo", bson.D{})
	assert.Nil(t, err)
	c.brk = new(dropBreaker)
	_, err = c.Distinct(context.Background(), "foo", bson.D{{Key: "foo", Value: 1}})
	assert.Equal(t, errDummy, err)
}

func TestCollection_EstimatedDocumentCount(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockCollection := NewMockmonCollection(ctrl)
	mockCollection.EXPECT().EstimatedDocumentCount(gomock.Any(), gomock.Any()).Return(int64(0), nil)
	c := newTestCollection(mockCollection, breaker.GetBreaker("localhost"))
	_, err := c.EstimatedDocumentCount(context.Background())
	assert.Nil(t, err)
	c.brk = new(dropBreaker)
	_, err = c.EstimatedDocumentCount(context.Background())
	assert.Equal(t, errDummy, err)
}

func TestCollection_Find(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockCollection := NewMockmonCollection(ctrl)
	mockCollection.EXPECT().Find(gomock.Any(), gomock.Any(), gomock.Any()).Return(&mongo.Cursor{}, nil)
	c := newTestCollection(mockCollection, breaker.GetBreaker("localhost"))
	filter := bson.D{{Key: "x", Value: 1}}
	_, err := c.Find(context.Background(), filter, options.Find())
	assert.Nil(t, err)
	c.brk = new(dropBreaker)
	_, err = c.Find(context.Background(), filter, options.Find())
	assert.Equal(t, errDummy, err)
}

func TestCollection_FindOne(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockCollection := NewMockmonCollection(ctrl)
	mockCollection.EXPECT().FindOne(gomock.Any(), gomock.Any(), gomock.Any()).Return(&mongo.SingleResult{})
	c := newTestCollection(mockCollection, breaker.GetBreaker("localhost"))
	filter := bson.D{{Key: "x", Value: 1}}
	_, err := c.FindOne(context.Background(), filter)
	assert.Equal(t, mongo.ErrNoDocuments, err)
	c.brk = new(dropBreaker)
	_, err = c.FindOne(context.Background(), filter)
	assert.Equal(t, errDummy, err)
}

func TestCollection_FindOneAndDelete(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockCollection := NewMockmonCollection(ctrl)
	mockCollection.EXPECT().FindOneAndDelete(gomock.Any(), gomock.Any(), gomock.Any()).Return(&mongo.SingleResult{})
	c := newTestCollection(mockCollection, breaker.GetBreaker("localhost"))
	filter := bson.D{}
	mockCollection.EXPECT().FindOneAndDelete(gomock.Any(), gomock.Any(), gomock.Any()).Return(&mongo.SingleResult{})
	_, err := c.FindOneAndDelete(context.Background(), filter, options.FindOneAndDelete())
	assert.Equal(t, mongo.ErrNoDocuments, err)
	_, err = c.FindOneAndDelete(context.Background(), filter, options.FindOneAndDelete())
	assert.Equal(t, mongo.ErrNoDocuments, err)
	c.brk = new(dropBreaker)
	_, err = c.FindOneAndDelete(context.Background(), bson.D{{Key: "foo", Value: "bar"}})
	assert.Equal(t, errDummy, err)
}

func TestCollection_FindOneAndReplace(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockCollection := NewMockmonCollection(ctrl)
	mockCollection.EXPECT().FindOneAndReplace(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).Return(&mongo.SingleResult{})
	c := newTestCollection(mockCollection, breaker.GetBreaker("localhost"))
	filter := bson.D{{Key: "x", Value: 1}}
	replacement := bson.D{{Key: "x", Value: 2}}
	opts := options.FindOneAndReplace().SetUpsert(true)
	mockCollection.EXPECT().FindOneAndReplace(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).Return(&mongo.SingleResult{})
	_, err := c.FindOneAndReplace(context.Background(), filter, replacement, opts)
	assert.Equal(t, mongo.ErrNoDocuments, err)
	_, err = c.FindOneAndReplace(context.Background(), filter, replacement, opts)
	assert.Equal(t, mongo.ErrNoDocuments, err)
	c.brk = new(dropBreaker)
	_, err = c.FindOneAndReplace(context.Background(), filter, replacement, opts)
	assert.Equal(t, errDummy, err)
}

func TestCollection_FindOneAndUpdate(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockCollection := NewMockmonCollection(ctrl)
	mockCollection.EXPECT().FindOneAndUpdate(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).Return(&mongo.SingleResult{})
	c := newTestCollection(mockCollection, breaker.GetBreaker("localhost"))
	filter := bson.D{{Key: "x", Value: 1}}
	update := bson.D{{Key: "$x", Value: 2}}
	mockCollection.EXPECT().FindOneAndUpdate(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).Return(&mongo.SingleResult{})
	opts := options.FindOneAndUpdate().SetUpsert(true)
	_, err := c.FindOneAndUpdate(context.Background(), filter, update, opts)
	assert.Equal(t, mongo.ErrNoDocuments, err)
	_, err = c.FindOneAndUpdate(context.Background(), filter, update, opts)
	assert.Equal(t, mongo.ErrNoDocuments, err)
	c.brk = new(dropBreaker)
	_, err = c.FindOneAndUpdate(context.Background(), filter, update, opts)
	assert.Equal(t, errDummy, err)
}

func TestCollection_FindOneAndUpdate_NoDocumentsLog(t *testing.T) {
	const (
		errorLevel = `"level":"error"`
		slowLevel  = `"level":"slow"`
		infoLevel  = `"level":"info"`
	)

	wrapped := fmt.Errorf("wrapped: %w", mongo.ErrNoDocuments)
	fault := mongo.CommandError{Code: 91, Message: "shutdown in progress"}
	tests := []struct {
		name     string
		suppress bool
		err      error
		slow     bool
		level    string // empty means no logs at all
		status   codes.Code
	}{
		{"default sentinel", false, mongo.ErrNoDocuments, false, errorLevel, codes.Ok},
		{"default slow sentinel", false, mongo.ErrNoDocuments, true, errorLevel, codes.Ok},
		{"default success", false, nil, false, infoLevel, codes.Ok},
		{"opt-in sentinel", true, mongo.ErrNoDocuments, false, "", codes.Ok},
		{"opt-in wrapped sentinel", true, wrapped, false, "", codes.Ok},
		{"opt-in slow sentinel", true, mongo.ErrNoDocuments, true, slowLevel, codes.Ok},
		{"opt-in success", true, nil, false, infoLevel, codes.Ok},
		{"opt-in fault", true, fault, false, errorLevel, codes.Error},
		{"opt-in slow fault", true, fault, true, errorLevel, codes.Error},
		{"opt-in canceled in driver", true, context.Canceled, false, errorLevel, codes.Error},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			threshold := slowThreshold.Load()
			t.Cleanup(func() { SetSlowThreshold(threshold) })
			SetSlowThreshold(time.Minute)
			if test.slow {
				// any elapsed time is slow
				SetSlowThreshold(-1)
			}

			exporter := tracetest.NewInMemoryExporter(t)
			buf := logtest.NewCollector(t)
			mockCollection := NewMockmonCollection(gomock.NewController(t))
			mockCollection.EXPECT().FindOneAndUpdate(gomock.Any(), gomock.Any(), gomock.Any()).
				Return(mongo.NewSingleResultFromDocument(bson.D{}, test.err, nil))
			c := newTestCollection(mockCollection, breaker.NewBreaker())

			ctx := context.Background()
			if test.suppress {
				ctx = WithFindOneAndUpdateNoDocumentsLogSuppressed(ctx)
			}
			_, err := c.FindOneAndUpdate(ctx, bson.M{"filterKey": 1}, bson.M{"updateKey": 2})
			assert.Equal(t, test.err, err)

			if test.level == "" {
				assert.Empty(t, buf.String())
			} else {
				assert.Contains(t, buf.String(), `"duration":`)
				assert.Contains(t, buf.String(), findOneAndUpdate)
				assert.Contains(t, buf.String(), "filterKey")
				assert.Contains(t, buf.String(), "updateKey")
			}
			for _, level := range []string{errorLevel, slowLevel, infoLevel} {
				if level == test.level {
					assert.Contains(t, buf.String(), level)
				} else {
					assert.NotContains(t, buf.String(), level)
				}
			}

			spans := exporter.GetSpans()
			if assert.Len(t, spans, 1) {
				assert.Equal(t, test.status, spans[0].Status.Code)
			}
		})
	}
}

func TestCollection_FindOneAndUpdate_NoDocumentsLogSwitches(t *testing.T) {
	tests := []struct {
		name    string
		disable func()
		slow    bool
	}{
		{"slow log disabled", func() { logSlowMon.Set(false) }, false},
		{"all logs disabled", DisableLog, false},
		{"info log disabled", DisableInfoLog, true},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			threshold, info, slow := slowThreshold.Load(), logMon.True(), logSlowMon.True()
			t.Cleanup(func() {
				SetSlowThreshold(threshold)
				logMon.Set(info)
				logSlowMon.Set(slow)
			})
			// any elapsed time is slow
			SetSlowThreshold(-1)
			test.disable()

			buf := logtest.NewCollector(t)
			mockCollection := NewMockmonCollection(gomock.NewController(t))
			mockCollection.EXPECT().FindOneAndUpdate(gomock.Any(), gomock.Any(), gomock.Any()).
				Return(mongo.NewSingleResultFromDocument(bson.D{}, mongo.ErrNoDocuments, nil))
			c := newTestCollection(mockCollection, breaker.NewBreaker())

			ctx := WithFindOneAndUpdateNoDocumentsLogSuppressed(context.Background())
			_, err := c.FindOneAndUpdate(ctx, bson.D{}, bson.D{})
			assert.Equal(t, mongo.ErrNoDocuments, err)
			if test.slow {
				assert.Contains(t, buf.String(), `"level":"slow"`)
			} else {
				assert.Empty(t, buf.String())
			}
		})
	}
}

func TestCollection_FindOneAndUpdate_NoDocumentsLogBreaker(t *testing.T) {
	const maxCalls = 1000
	fault := mongo.CommandError{Code: 91, Message: "shutdown in progress"}

	for _, suppress := range []bool{false, true} {
		t.Run(fmt.Sprintf("suppress=%t", suppress), func(t *testing.T) {
			logtest.Discard(t)
			var calls int
			result := mongo.NewSingleResultFromDocument(bson.D{}, mongo.ErrNoDocuments, nil)
			mockCollection := NewMockmonCollection(gomock.NewController(t))
			mockCollection.EXPECT().FindOneAndUpdate(gomock.Any(), gomock.Any(), gomock.Any()).
				DoAndReturn(func(context.Context, any, any,
					...options.Lister[options.FindOneAndUpdateOptions]) *mongo.SingleResult {
					calls++
					return result
				}).AnyTimes()

			ctx := context.Background()
			if suppress {
				ctx = WithFindOneAndUpdateNoDocumentsLogSuppressed(ctx)
			}

			// no documents never opens the breaker
			c := newTestCollection(mockCollection, breaker.NewBreaker())
			for i := 0; i < 100; i++ {
				_, err := c.FindOneAndUpdate(ctx, bson.D{}, bson.D{})
				assert.ErrorIs(t, err, mongo.ErrNoDocuments)
			}
			assert.Equal(t, 100, calls)

			// real faults open the breaker, and rejected calls don't reach the driver
			result = mongo.NewSingleResultFromDocument(bson.D{}, fault, nil)
			c = newTestCollection(mockCollection, breaker.NewBreaker())
			var opened bool
			for i := 0; i < maxCalls && !opened; i++ {
				before := calls
				_, err := c.FindOneAndUpdate(ctx, bson.D{}, bson.D{})
				if errors.Is(err, breaker.ErrServiceUnavailable) {
					opened = true
					assert.Equal(t, before, calls)
				} else {
					assert.Equal(t, fault, err)
					assert.Equal(t, before+1, calls)
				}
			}
			assert.True(t, opened)
		})
	}
}

func TestCollection_FindOneAndUpdate_NoDocumentsLogCanceled(t *testing.T) {
	// no expectations, any driver call fails the test
	mockCollection := NewMockmonCollection(gomock.NewController(t))
	c := newTestCollection(mockCollection, breaker.NewBreaker())
	buf := logtest.NewCollector(t)

	ctx, cancel := context.WithCancel(context.Background())
	derived := WithFindOneAndUpdateNoDocumentsLogSuppressed(ctx)
	assert.NoError(t, derived.Err())
	cancel()
	assert.ErrorIs(t, derived.Err(), context.Canceled)

	res, err := c.FindOneAndUpdate(derived, bson.D{}, bson.D{})
	assert.Nil(t, res)
	assert.Equal(t, context.Canceled, err)
	assert.Empty(t, buf.String())
}

func TestCollection_FindOneAndUpdate_NoDocumentsLogOtherMethods(t *testing.T) {
	result := mongo.NewSingleResultFromDocument(bson.D{}, mongo.ErrNoDocuments, nil)
	ctx := WithFindOneAndUpdateNoDocumentsLogSuppressed(context.Background())
	mockCollection := NewMockmonCollection(gomock.NewController(t))
	c := newTestCollection(mockCollection, breaker.NewBreaker())
	mockCollection.EXPECT().FindOne(gomock.Any(), gomock.Any()).Return(result)
	mockCollection.EXPECT().FindOneAndDelete(gomock.Any(), gomock.Any()).Return(result)
	mockCollection.EXPECT().FindOneAndReplace(gomock.Any(), gomock.Any(), gomock.Any()).Return(result)
	mockCollection.EXPECT().UpdateOne(gomock.Any(), gomock.Any(), gomock.Any()).
		Return(nil, mongo.ErrNoDocuments)
	mockCollection.EXPECT().UpdateMany(gomock.Any(), gomock.Any(), gomock.Any()).
		Return(nil, mongo.ErrNoDocuments)

	tests := map[string]func() error{
		findOne: func() error {
			_, err := c.FindOne(ctx, bson.D{})
			return err
		},
		findOneAndDelete: func() error {
			_, err := c.FindOneAndDelete(ctx, bson.D{})
			return err
		},
		findOneAndReplace: func() error {
			_, err := c.FindOneAndReplace(ctx, bson.D{}, bson.D{})
			return err
		},
		updateOne: func() error {
			_, err := c.UpdateOne(ctx, bson.D{}, bson.D{})
			return err
		},
		updateMany: func() error {
			_, err := c.UpdateMany(ctx, bson.D{}, bson.D{})
			return err
		},
	}

	for method, call := range tests {
		t.Run(method, func(t *testing.T) {
			buf := logtest.NewCollector(t)
			assert.Equal(t, mongo.ErrNoDocuments, call())
			assert.Contains(t, buf.String(), `"level":"error"`)
			assert.Contains(t, buf.String(), method)
		})
	}
}

func TestCollection_InsertOne(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockCollection := NewMockmonCollection(ctrl)
	mockCollection.EXPECT().InsertOne(gomock.Any(), gomock.Any(), gomock.Any()).Return(&mongo.InsertOneResult{}, nil)
	c := newTestCollection(mockCollection, breaker.GetBreaker("localhost"))
	res, err := c.InsertOne(context.Background(), bson.D{{Key: "foo", Value: "bar"}})
	assert.Nil(t, err)
	assert.NotNil(t, res)
	c.brk = new(dropBreaker)
	_, err = c.InsertOne(context.Background(), bson.D{{Key: "foo", Value: "bar"}})
	assert.Equal(t, errDummy, err)
}

func TestCollection_InsertMany(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockCollection := NewMockmonCollection(ctrl)
	mockCollection.EXPECT().InsertMany(gomock.Any(), gomock.Any(), gomock.Any()).Return(&mongo.InsertManyResult{}, nil)
	c := newTestCollection(mockCollection, breaker.GetBreaker("localhost"))
	_, err := c.InsertMany(context.Background(), []any{
		bson.D{{Key: "foo", Value: "bar"}},
		bson.D{{Key: "foo", Value: "baz"}},
	})
	assert.Nil(t, err)
	c.brk = new(dropBreaker)
	_, err = c.InsertMany(context.Background(), []any{bson.D{{Key: "foo", Value: "bar"}}})
	assert.Equal(t, errDummy, err)
}

func TestCollection_DeleteOne(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockCollection := NewMockmonCollection(ctrl)
	mockCollection.EXPECT().DeleteOne(gomock.Any(), gomock.Any(), gomock.Any()).Return(&mongo.DeleteResult{}, nil)
	c := newTestCollection(mockCollection, breaker.GetBreaker("localhost"))
	_, err := c.DeleteOne(context.Background(), bson.D{{Key: "foo", Value: "bar"}})
	assert.Nil(t, err)
	c.brk = new(dropBreaker)
	_, err = c.DeleteOne(context.Background(), bson.D{{Key: "foo", Value: "bar"}})
	assert.Equal(t, errDummy, err)
}

func TestCollection_DeleteMany(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockCollection := NewMockmonCollection(ctrl)
	mockCollection.EXPECT().DeleteMany(gomock.Any(), gomock.Any(), gomock.Any()).Return(&mongo.DeleteResult{}, nil)
	c := newTestCollection(mockCollection, breaker.GetBreaker("localhost"))
	_, err := c.DeleteMany(context.Background(), bson.D{{Key: "foo", Value: "bar"}})
	assert.Nil(t, err)
	c.brk = new(dropBreaker)
	_, err = c.DeleteMany(context.Background(), bson.D{{Key: "foo", Value: "bar"}})
	assert.Equal(t, errDummy, err)
}

func TestCollection_ReplaceOne(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockCollection := NewMockmonCollection(ctrl)
	mockCollection.EXPECT().ReplaceOne(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).Return(&mongo.UpdateResult{}, nil)
	c := newTestCollection(mockCollection, breaker.GetBreaker("localhost"))
	_, err := c.ReplaceOne(context.Background(), bson.D{{Key: "foo", Value: "bar"}},
		bson.D{{Key: "foo", Value: "baz"}},
	)
	assert.Nil(t, err)
	c.brk = new(dropBreaker)
	_, err = c.ReplaceOne(context.Background(), bson.D{{Key: "foo", Value: "bar"}},
		bson.D{{Key: "foo", Value: "baz"}})
	assert.Equal(t, errDummy, err)
}

func TestCollection_UpdateOne(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockCollection := NewMockmonCollection(ctrl)
	mockCollection.EXPECT().UpdateOne(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).Return(&mongo.UpdateResult{}, nil)
	c := newTestCollection(mockCollection, breaker.GetBreaker("localhost"))
	_, err := c.UpdateOne(context.Background(), bson.D{{Key: "foo", Value: "bar"}},
		bson.D{{Key: "$set", Value: bson.D{{Key: "baz", Value: "qux"}}}})
	assert.Nil(t, err)
	c.brk = new(dropBreaker)
	_, err = c.UpdateOne(context.Background(), bson.D{{Key: "foo", Value: "bar"}},
		bson.D{{Key: "$set", Value: bson.D{{Key: "baz", Value: "qux"}}}})
	assert.Equal(t, errDummy, err)
}

func TestCollection_UpdateByID(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockCollection := NewMockmonCollection(ctrl)
	mockCollection.EXPECT().UpdateByID(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).Return(&mongo.UpdateResult{}, nil)
	c := newTestCollection(mockCollection, breaker.GetBreaker("localhost"))
	_, err := c.UpdateByID(context.Background(), bson.NewObjectID(),
		bson.D{{Key: "$set", Value: bson.D{{Key: "baz", Value: "qux"}}}})
	assert.Nil(t, err)
	c.brk = new(dropBreaker)
	_, err = c.UpdateByID(context.Background(), bson.NewObjectID(),
		bson.D{{Key: "$set", Value: bson.D{{Key: "baz", Value: "qux"}}}})
	assert.Equal(t, errDummy, err)
}

func TestCollection_UpdateMany(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockCollection := NewMockmonCollection(ctrl)
	mockCollection.EXPECT().UpdateMany(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).Return(&mongo.UpdateResult{}, nil)
	c := newTestCollection(mockCollection, breaker.GetBreaker("localhost"))
	_, err := c.UpdateMany(context.Background(), bson.D{{Key: "foo", Value: "bar"}},
		bson.D{{Key: "$set", Value: bson.D{{Key: "baz", Value: "qux"}}}})
	assert.Nil(t, err)
	c.brk = new(dropBreaker)
	_, err = c.UpdateMany(context.Background(), bson.D{{Key: "foo", Value: "bar"}},
		bson.D{{Key: "$set", Value: bson.D{{Key: "baz", Value: "qux"}}}})
	assert.Equal(t, errDummy, err)
}

func TestCollection_Watch(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockCollection := NewMockmonCollection(ctrl)
	mockCollection.EXPECT().Watch(gomock.Any(), gomock.Any(), gomock.Any()).Return(&mongo.ChangeStream{}, nil)
	c := newTestCollection(mockCollection, breaker.GetBreaker("localhost"))
	_, err := c.Watch(context.Background(), bson.D{{Key: "foo", Value: "bar"}})
	assert.Nil(t, err)
}

func TestCollection_Clone(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockCollection := NewMockmonCollection(ctrl)
	mockCollection.EXPECT().Clone(gomock.Any()).Return(nil)
	c := newTestCollection(mockCollection, breaker.GetBreaker("localhost"))
	cc := c.Clone()
	assert.Nil(t, cc)
}

func TestCollection_Database(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockCollection := NewMockmonCollection(ctrl)
	mockCollection.EXPECT().Database().Return(nil)
	c := newTestCollection(mockCollection, breaker.GetBreaker("localhost"))
	db := c.Database()
	assert.Nil(t, db)
}

func TestCollection_Drop(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockCollection := NewMockmonCollection(ctrl)
	mockCollection.EXPECT().Drop(gomock.Any()).Return(nil)
	c := newTestCollection(mockCollection, breaker.GetBreaker("localhost"))
	err := c.Drop(context.Background())
	assert.Nil(t, err)
}

func TestCollection_Indexes(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockCollection := NewMockmonCollection(ctrl)
	idx := mongo.IndexView{}
	mockCollection.EXPECT().Indexes().Return(idx)
	c := newTestCollection(mockCollection, breaker.GetBreaker("localhost"))
	index := c.Indexes()
	assert.Equal(t, index, idx)
}

func TestDecoratedCollection_LogDuration(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockCollection := NewMockmonCollection(ctrl)
	c := newTestCollection(mockCollection, breaker.GetBreaker("localhost"))

	buf := logtest.NewCollector(t)

	buf.Reset()
	c.logDuration(context.Background(), "foo", timex.Now(), nil, "bar")
	assert.Contains(t, buf.String(), "foo")
	assert.Contains(t, buf.String(), "bar")

	buf.Reset()
	c.logDuration(context.Background(), "foo", timex.Now(), errors.New("bar"), make(chan int))
	assert.Contains(t, buf.String(), "foo")
	assert.Contains(t, buf.String(), "bar")

	buf.Reset()
	c.logDuration(context.Background(), "foo", timex.Now(), nil, make(chan int))
	assert.Contains(t, buf.String(), "foo")

	buf.Reset()
	c.logDuration(context.Background(), "foo", timex.Now()-slowThreshold.Load()*2,
		nil, make(chan int))
	assert.Contains(t, buf.String(), "foo")
	assert.Contains(t, buf.String(), "slowcall")

	buf.Reset()
	c.logDuration(context.Background(), "foo", timex.Now()-slowThreshold.Load()*2,
		errors.New("bar"), make(chan int))
	assert.Contains(t, buf.String(), "foo")
	assert.Contains(t, buf.String(), "bar")

	buf.Reset()
	c.logDuration(context.Background(), "foo", timex.Now()-slowThreshold.Load()*2,
		errors.New("bar"))
	assert.Contains(t, buf.String(), "foo")

	buf.Reset()
	c.logDuration(context.Background(), "foo", timex.Now()-slowThreshold.Load()*2, nil)
	assert.Contains(t, buf.String(), "foo")
	assert.Contains(t, buf.String(), "slowcall")
}

func TestAcceptable(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want bool
	}{
		{"NilError", nil, true},
		{"NoDocuments", mongo.ErrNoDocuments, true},
		{"NilValue", mongo.ErrNilValue, true},
		{"NilDocument", mongo.ErrNilDocument, true},
		{"NilCursor", mongo.ErrNilCursor, true},
		{"EmptySlice", mongo.ErrEmptySlice, true},
		{"DuplicateKeyError", mongo.WriteException{WriteErrors: []mongo.WriteError{{Code: duplicateKeyCode}}}, true},
		{"OtherError", errors.New("other error"), false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, acceptable(tt.err))
		})
	}
}

func TestIsDupKeyError(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want bool
	}{
		{"NilError", nil, false},
		{"NonDupKeyError", errors.New("some other error"), false},
		{"DupKeyError", mongo.WriteException{WriteErrors: []mongo.WriteError{{Code: duplicateKeyCode}}}, true},
		{"OtherMongoError", mongo.WriteException{WriteErrors: []mongo.WriteError{{Code: 12345}}}, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, isDupKeyError(tt.err))
		})
	}
}

func newTestCollection(collection monCollection, brk breaker.Breaker) *decoratedCollection {
	return &decoratedCollection{
		Collection: collection,
		name:       "test",
		brk:        brk,
	}
}

type mockPromise struct {
	accepted bool
	reason   string
}

func (p *mockPromise) Accept() {
	p.accepted = true
}

func (p *mockPromise) Reject(reason string) {
	p.reason = reason
}

type dropBreaker struct{}

func (d *dropBreaker) Name() string {
	return "dummy"
}

func (d *dropBreaker) Allow() (breaker.Promise, error) {
	return nil, errDummy
}

func (d *dropBreaker) AllowCtx(_ context.Context) (breaker.Promise, error) {
	return nil, errDummy
}

func (d *dropBreaker) Do(_ func() error) error {
	return nil
}

func (d *dropBreaker) DoCtx(_ context.Context, _ func() error) error {
	return nil
}

func (d *dropBreaker) DoWithAcceptable(_ func() error, _ breaker.Acceptable) error {
	return errDummy
}

func (d *dropBreaker) DoWithAcceptableCtx(_ context.Context, _ func() error, _ breaker.Acceptable) error {
	return errDummy
}

func (d *dropBreaker) DoWithFallback(_ func() error, _ breaker.Fallback) error {
	return nil
}

func (d *dropBreaker) DoWithFallbackCtx(_ context.Context, _ func() error, _ breaker.Fallback) error {
	return nil
}

func (d *dropBreaker) DoWithFallbackAcceptable(_ func() error, _ breaker.Fallback,
	_ breaker.Acceptable) error {
	return nil
}

func (d *dropBreaker) DoWithFallbackAcceptableCtx(_ context.Context, _ func() error,
	_ breaker.Fallback, _ breaker.Acceptable) error {
	return nil
}
