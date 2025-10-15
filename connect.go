package honeycomb

import (
	"log"

	"github.com/hivemindd/kit/honeycomb/service"
	"github.com/hivemindd/kit/honeycomb/store"
	"github.com/hivemindd/kit/queue"
	"go.uber.org/zap"
)

func Connect(databaseURI string, logger *zap.Logger, honeycombEventsQueue string, q *queue.RabbitQueue) service.HoneycombClientAPI {
	psqlConn, err := connectPostgres(databaseURI)
	if err != nil {
		log.Fatal("Failed to connect to postgres", zap.String("databaseuri", databaseURI), zap.Error(err))
	}
	postgresStore := store.NewPostgresStore(psqlConn)

	return service.NewHoneycombClient(postgresStore, logger, honeycombEventsQueue, q)
}
