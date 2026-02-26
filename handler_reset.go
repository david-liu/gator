package main

import (
	"context"
	"fmt"
)

func handleReset(s *state, c command) error {
	err := s.db.DeleteAllUsers(context.Background())

	if err != nil {
		return fmt.Errorf("couldn't delete users %w", err)
	}

	fmt.Printf("Database reset successfully!")

	return nil

}
