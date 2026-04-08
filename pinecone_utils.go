package main

import (
	"context"
	"log"

	"github.com/pinecone-io/go-pinecone/v5/pinecone"
)

func upsertEmbeddings(pc *pinecone.Client, vectors []*pinecone.Vector) (uint32, error) {
	idx, err := pc.DescribeIndex(context.Background(), "go-milerag")
	if err != nil {
		log.Fatalf("Failed to describe index \"%v\": %v", idx.Name, err)
	}

	idxConnection, err := pc.Index(pinecone.NewIndexConnParams{Host: idx.Host})
	if err != nil {
		log.Fatalf("Failed to create IndexConnection for Host: %v: %v", idx.Host, err)
	}
	count, err := idxConnection.UpsertVectors(context.Background(), vectors)
	if err != nil {
		log.Fatalf("Failed to upsert vectors: %v", err)
	}
	return count, err
}
