package main

import (
	"log"
	"time"

	"github.com/Keyur3766/customer-support-agent/internal/db"
	"github.com/Keyur3766/customer-support-agent/internal/env"
	"github.com/Keyur3766/customer-support-agent/internal/store"
	"github.com/joho/godotenv"
)

func main() {
	// ctx := context.Background()
	// client := openai.NewClient(
	// 	option.WithAPIKey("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"), // defaults to os.LookupEnv("OPENAI_API_KEY")
	// )

	// question := "Do you know my name, if yes provide me"

	// resp, err := client.Responses.New(ctx, responses.ResponseNewParams{
	// 	Input: responses.ResponseNewParamsInputUnion{OfString: openai.String(question)},
	// 	Model: openai.ChatModelGPT5_2,
	// })

	// if err != nil {
	// 	panic(err)
	// }

	// println(resp.OutputText())

	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	cfg := config{
		addr: env.GetString("ADDR", ":8080"),
		db: dbConfig{
			addr:               env.GetString("DB_ADDR", "postgres://keyurnagar:3766@localhost/customer_support_agent?sslmode=disable"),
			maxOpenConnections: env.GetInt("DB_MAX_OPEN_CONNS", 30),
			maxIdleConnections: env.GetInt("DB_MAX_IDLE_CONNS", 30),
			maxIdleTime:        env.GetString("DB_MAX_IDLE_TIME", "15m"),
		},
		auth: authConfig{
			secret: env.GetString("JWT_SECRET", "change-me-in-production"),
			exp:    time.Hour * 24 * 3, // 3 days
			iss:    env.GetString("JWT_ISS", "customer-support-agent"),
		},
	}

	db, err := db.New(cfg.db.addr, cfg.db.maxOpenConnections, cfg.db.maxIdleConnections, cfg.db.maxIdleTime)

	// defer db.Close()

	if err != nil {
		log.Fatal("Error while connecting to DB: ", err)
	}

	log.Println("Database connection established successfully")

	if err != nil {
		log.Panic(err)
	}
	store := store.NewPostgresStorage(db)

	app := &application{
		config: cfg,
		store:  store,
	}

	mux := app.mount()

	log.Fatal(app.run(mux))
}
