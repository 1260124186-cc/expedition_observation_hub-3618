package app

import (
	"example.com/expedition-observation-hub/internal/audit"
	"example.com/expedition-observation-hub/internal/catalog"
	"example.com/expedition-observation-hub/internal/clock"
	"example.com/expedition-observation-hub/internal/metrics"
	"example.com/expedition-observation-hub/internal/queue"
	"example.com/expedition-observation-hub/internal/review"
	"example.com/expedition-observation-hub/internal/storage"
	"example.com/expedition-observation-hub/internal/workflow"
)

type App struct {
	Intake     *workflow.Intake
	Classifier *workflow.Classifier
	Publisher  *workflow.Publisher
	Catalog    *catalog.Service
	Queue      *queue.Queue
	Counters   *metrics.Counters
	Health     *metrics.Health
	Audit      *audit.Logger
	Review     *review.Analyzer
}

func New() *App {
	c := clock.System{}
	memory := catalog.NewMemory()
	journal := storage.NewJournal()
	snapshot := storage.NewSnapshot()
	service := catalog.NewService(memory, memory, journal, snapshot, c)
	counters := &metrics.Counters{}
	return &App{Intake: workflow.NewIntake(service, c), Classifier: workflow.NewClassifier(service, c), Publisher: workflow.NewPublisher(service, c), Catalog: service, Queue: queue.New(), Counters: counters, Health: metrics.NewHealth(c.Now()), Audit: audit.New(), Review: review.NewAnalyzer()}
}
