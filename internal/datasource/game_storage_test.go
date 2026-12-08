package datasource

import (
	"context"
	"crypto/rand"
	"strings"

	"github.com/Anna767643/tic-tac-toe/internal/domain"
	"testing"
	"time"

	uuid "github.com/google/uuid"
)

// ------------- GAMES -------------

func TestInsertIntoGames(t *testing.T) {
	db, err := NewDBPool("postgres://postgres:12345@localhost:5432/tic_tac_toe")
	if err != nil {
		t.Fatalf("Failed to connect to the database: %v", err)
	}
	defer db.pool.Close()

	validUser := userEntity{
		UUID:         uuid.New(),
		Login:        rand.Text(),
		PasswordHash: rand.Text(),
		CreateAt:     time.Now(),
	}

	ctxSetup, cancelSetup := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancelSetup()

	err = db.insertIntoUsers(ctxSetup, validUser)
	if err != nil {
		t.Fatalf("Error to insert: %v", err)
	}

	testCases := []struct {
		name          string
		game          gameEntity
		expectedError string
	}{
		{
			name: "OK",
			game: gameEntity{
				UUID:         uuid.New(),
				Board:        "0, 0, 0, 0, 0, 0, 0, 0, 0",
				WithComputer: true,
				State:        domain.StateNextMove,
				NextPlayer:   &validUser.UUID,

				UUIDPlayerFirst: validUser.UUID,
				UpdatedAt:       time.Now(),
			},
			expectedError: "",
		},
		{
			name: "Error to insert",
			game: gameEntity{
				UUID:         uuid.Nil,
				Board:        "0, 0, 0, 0, 0, 0, 0, 0, 0",
				WithComputer: true,
				State:        domain.StateNextMove,
				NextPlayer:   &validUser.UUID,

				UUIDPlayerFirst: uuid.Nil,
				UpdatedAt:       time.Now(),
			},
			expectedError: "repository: insert game",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()

			err := db.insertIntoGames(ctx, tc.game)

			if tc.expectedError == "" {
				if err != nil {
					t.Fatalf("Expected no error, but got: %v", err)
				}

				newGame, err := db.selectFromGames(ctx, tc.game.UUID)
				if err != nil {
					t.Fatalf("Failed to retrieve game after insert: %v", err)
				}

				if newGame.UUID != tc.game.UUID {
					t.Errorf("UUID: got %s, want %s", newGame.UUID, tc.game.UUID)
				}
				if newGame.Board != tc.game.Board {
					t.Errorf("Board: got %s, want %s", newGame.Board, tc.game.Board)
				}
				if newGame.UUIDPlayerFirst != tc.game.UUIDPlayerFirst {
					t.Errorf("UUIDPlayerFirst: got %s, want %s", newGame.UUIDPlayerFirst, tc.game.UUIDPlayerFirst)
				}

			} else {
				if err == nil {
					t.Fatalf("Expected error containing %q, but got nil", tc.expectedError)
				}

				if !strings.Contains(strings.ToLower(err.Error()), tc.expectedError) {
					t.Errorf("Expected error to contain %q, but got: %v", tc.expectedError, err)
				}
			}

		})
	}
}

func TestUpdateGames(t *testing.T) {
	db, err := NewDBPool("postgres://postgres:12345@localhost:5432/tic_tac_toe")
	if err != nil {
		t.Fatalf("Failed to connect to the database: %v", err)
	}
	defer db.pool.Close()

	validUser := userEntity{
		UUID:         uuid.New(),
		Login:        rand.Text(),
		PasswordHash: rand.Text(),
		CreateAt:     time.Now(),
	}

	validGame := gameEntity{
		UUID:         uuid.New(),
		Board:        "0, 0, 0, 0, 0, 0, 0, 0, 0",
		WithComputer: true,
		State:        domain.StateNextMove,
		NextPlayer:   &validUser.UUID,

		UUIDPlayerFirst: validUser.UUID,
		UpdatedAt:       time.Now(),
	}

	ctxSetup, cancelSetup := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancelSetup()

	err = db.insertIntoUsers(ctxSetup, validUser)
	if err != nil {
		t.Fatalf("Error to insert: %v", err)
	}

	err = db.insertIntoGames(ctxSetup, validGame)
	if err != nil {
		t.Fatalf("Error to insert: %v", err)
	}

	testCases := []struct {
		name          string
		game          gameEntity
		expectedError string
	}{
		{
			name: "OK",
			game: gameEntity{
				UUID:       validGame.UUID,
				Board:      "0, 1, 0, 0, 0, 0, 0, 0, 0",
				State:      domain.StateNextMove,
				NextPlayer: &validUser.UUID,

				UpdatedAt: time.Now(),
			},
			expectedError: "",
		},
		{
			name: "Error to update",
			game: gameEntity{
				UUID:  validGame.UUID,
				State: "teeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeest",
			},
			expectedError: "repository: update game",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()

			err := db.updateGames(ctx, tc.game)

			if tc.expectedError == "" {
				if err != nil {
					t.Fatalf("Expected no error, but got: %v", err)
				}

				newGame, err := db.selectFromGames(ctx, tc.game.UUID)
				if err != nil {
					t.Fatalf("Failed to retrieve game after insert: %v", err)
				}

				if newGame.Board != tc.game.Board {
					t.Errorf("Board: got %s, want %s", newGame.Board, tc.game.Board)
				}

			} else {
				if err == nil {
					t.Fatalf("Expected error containing %q, but got nil", tc.expectedError)
				}

				if !strings.Contains(strings.ToLower(err.Error()), tc.expectedError) {
					t.Errorf("Expected error to contain %q, but got: %v", tc.expectedError, err)
				}
			}

		})
	}
}

func TestUpdateSecondPlayerInGames(t *testing.T) {
	db, err := NewDBPool("postgres://postgres:12345@localhost:5432/tic_tac_toe")
	if err != nil {
		t.Fatalf("Failed to connect to the database: %v", err)
	}
	defer db.pool.Close()

	validUserFirst := userEntity{
		UUID:         uuid.New(),
		Login:        rand.Text(),
		PasswordHash: rand.Text(),
		CreateAt:     time.Now(),
	}

	validUserSecond := userEntity{
		UUID:         uuid.New(),
		Login:        rand.Text(),
		PasswordHash: rand.Text(),
		CreateAt:     time.Now(),
	}

	validGame := gameEntity{
		UUID:         uuid.New(),
		Board:        "0, 0, 0, 0, 0, 0, 0, 0, 0",
		WithComputer: false,
		State:        domain.StateWaitUsers,

		UUIDPlayerFirst: validUserFirst.UUID,
		UpdatedAt:       time.Now(),
	}

	ctxSetup, cancelSetup := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancelSetup()

	err = db.insertIntoUsers(ctxSetup, validUserFirst)
	if err != nil {
		t.Fatalf("Error to insert: %v", err)
	}

	err = db.insertIntoUsers(ctxSetup, validUserSecond)
	if err != nil {
		t.Fatalf("Error to insert: %v", err)
	}

	err = db.insertIntoGames(ctxSetup, validGame)
	if err != nil {
		t.Fatalf("Error to insert: %v", err)
	}

	testCases := []struct {
		name          string
		game          gameEntity
		expectedError string
		cancelCtx     bool
	}{
		{
			name: "domain.ErrAddUser: add first user two times",
			game: gameEntity{
				UUID:         validGame.UUID,
				Board:        "0, 0, 0, 0, 0, 0, 0, 0, 0",
				WithComputer: false,
				State:        domain.StateNextMove,
				NextPlayer:   &validUserFirst.UUID,

				UUIDPlayerFirst:  validUserFirst.UUID,
				UUIDPlayerSecond: &validUserFirst.UUID,

				UpdatedAt: time.Now(),
			},
			expectedError: domain.ErrAddUser.Error(),
		},
		{
			name: "OK",
			game: gameEntity{
				UUID:         validGame.UUID,
				Board:        "0, 0, 0, 0, 0, 0, 0, 0, 0",
				WithComputer: false,
				State:        domain.StateNextMove,
				NextPlayer:   &validUserFirst.UUID,

				UUIDPlayerFirst:  validUserFirst.UUID,
				UUIDPlayerSecond: &validUserSecond.UUID,

				UpdatedAt: time.Now(),
			},
			expectedError: "",
		},
		{
			name: "Error to update",
			game: gameEntity{
				UUID:         validGame.UUID,
				Board:        "0, 0, 0, 0, 0, 0, 0, 0, 0",
				WithComputer: false,
				State:        "teeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeest",
				NextPlayer:   &validUserFirst.UUID,

				UUIDPlayerFirst:  validUserFirst.UUID,
				UUIDPlayerSecond: &validUserSecond.UUID,
				UpdatedAt:        time.Now(),
			},
			expectedError: "repository: update user in game ",
		},
		{
			name: "domain.ErrAddUser",
			game: gameEntity{
				UUID:         validGame.UUID,
				Board:        "0, 0, 0, 0, 0, 0, 0, 0, 0",
				WithComputer: false,
				State:        domain.StateNextMove,
				NextPlayer:   &validUserFirst.UUID,

				UUIDPlayerFirst:  validUserFirst.UUID,
				UUIDPlayerSecond: &validUserSecond.UUID,

				UpdatedAt: time.Now(),
			},
			expectedError: domain.ErrAddUser.Error(),
		},
		{
			name: "domain.ErrContextCanceled, repository: update user in game",
			game: gameEntity{
				UUID:         validGame.UUID,
				Board:        "0, 0, 0, 0, 0, 0, 0, 0, 0",
				WithComputer: false,
				State:        domain.StateNextMove,
				NextPlayer:   &validUserFirst.UUID,

				UUIDPlayerFirst:  validUserFirst.UUID,
				UUIDPlayerSecond: &validUserSecond.UUID,

				UpdatedAt: time.Now(),
			},
			expectedError: "repository: update user in game",
			cancelCtx:     true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			if tc.cancelCtx {
				cancel()
			} else {
				defer cancel()
			}

			err := db.updateSecondPlayerInGames(ctx, tc.game)

			if tc.expectedError == "" {
				if err != nil {
					t.Fatalf("Expected no error, but got: %v", err)
				}

				newGame, err := db.selectFromGames(ctx, tc.game.UUID)
				if err != nil {
					t.Fatalf("Failed to retrieve game after insert: %v", err)
				}

				if newGame.State != tc.game.State {
					t.Errorf("NextPlayer: got %s, want %s", newGame.State, tc.game.State)
				}

				if *newGame.NextPlayer != *tc.game.NextPlayer {
					t.Errorf("NextPlayer: got %v, want %v", newGame.NextPlayer, tc.game.NextPlayer)
				}

				if *newGame.UUIDPlayerSecond != *tc.game.UUIDPlayerSecond {
					t.Errorf("NextPlayer: got %v, want %v", newGame.UUIDPlayerSecond, tc.game.UUIDPlayerSecond)
				}
			} else {
				if err == nil {
					t.Fatalf("Expected error containing %q, but got nil", tc.expectedError)
				}

				if !strings.Contains(strings.ToLower(err.Error()), tc.expectedError) {
					t.Errorf("Expected error to contain %q, but got: %v", tc.expectedError, err)
				}
			}

		})
	}
}

func TestSelectAvaibleGamesFromGames(t *testing.T) {
	db, err := NewDBPool("postgres://postgres:12345@localhost:5432/tic_tac_toe")
	if err != nil {
		t.Fatalf("Failed to connect to the database: %v", err)
	}
	defer db.pool.Close()

	validUser := userEntity{
		UUID:         uuid.New(),
		Login:        rand.Text(),
		PasswordHash: rand.Text(),
		CreateAt:     time.Now(),
	}

	validGame := gameEntity{
		UUID:         uuid.New(),
		Board:        "0, 0, 0, 0, 0, 0, 0, 0, 0",
		WithComputer: false,
		State:        domain.StateNextMove,
		NextPlayer:   &validUser.UUID,

		UUIDPlayerFirst: validUser.UUID,
		UpdatedAt:       time.Now(),
	}

	ctxSetup, cancelSetup := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancelSetup()

	err = db.insertIntoUsers(ctxSetup, validUser)
	if err != nil {
		t.Fatalf("Error to insert: %v", err)
	}

	err = db.insertIntoGames(ctxSetup, validGame)
	if err != nil {
		t.Fatalf("Error to insert: %v", err)
	}

	testCases := []struct {
		name          string
		uuidUser      uuid.UUID
		expectedError string
		canceledCtx   bool
	}{
		{
			name:          "OK",
			uuidUser:      validUser.UUID,
			expectedError: "",
		},
		{
			name:          "Game not found",
			uuidUser:      uuid.New(),
			expectedError: "repository: select game for user",
			canceledCtx:   true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)

			if tc.canceledCtx {
				cancel()
			} else {
				defer cancel()
			}

			_, err := db.selectAvaibleGamesFromGames(ctx, tc.uuidUser)

			if tc.expectedError == "" {
				if err != nil {
					t.Fatalf("Expected no error, but got: %v", err)
				}
			} else {
				if err == nil {
					t.Fatalf("Expected error containing %q, but got nil", tc.expectedError)
				}

				if !strings.Contains(strings.ToLower(err.Error()), tc.expectedError) {
					t.Errorf("Expected error to contain %q, but got: %v", tc.expectedError, err)
				}
			}

		})
	}
}

func TestSelectFromGames(t *testing.T) {
	db, err := NewDBPool("postgres://postgres:12345@localhost:5432/tic_tac_toe")
	if err != nil {
		t.Fatalf("Failed to connect to the database: %v", err)
	}
	defer db.pool.Close()

	validUser := userEntity{
		UUID:         uuid.New(),
		Login:        rand.Text(),
		PasswordHash: rand.Text(),
		CreateAt:     time.Now(),
	}

	validGame := gameEntity{
		UUID:         uuid.New(),
		Board:        "0, 0, 0, 0, 0, 0, 0, 0, 0",
		WithComputer: false,
		State:        domain.StateNextMove,
		NextPlayer:   &validUser.UUID,

		UUIDPlayerFirst: validUser.UUID,
		UpdatedAt:       time.Now(),
	}

	ctxSetup, cancelSetup := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancelSetup()

	err = db.insertIntoUsers(ctxSetup, validUser)
	if err != nil {
		t.Fatalf("Error to insert: %v", err)
	}

	err = db.insertIntoGames(ctxSetup, validGame)
	if err != nil {
		t.Fatalf("Error to insert: %v", err)
	}

	testCases := []struct {
		name          string
		uuidGame      uuid.UUID
		expectedGame  gameEntity
		expectedError string
		canceledCtx   bool
	}{
		{
			name:          "OK",
			uuidGame:      validGame.UUID,
			expectedGame:  validGame,
			expectedError: "",
		},
		{
			name:          "Game not found",
			uuidGame:      uuid.New(),
			expectedError: domain.ErrGameNotFound.Error(),
		},
		{
			name:          "Game not found",
			uuidGame:      uuid.New(),
			expectedError: "epository: select game",
			canceledCtx:   true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)

			if tc.canceledCtx {
				cancel()
			} else {
				defer cancel()
			}

			game, err := db.selectFromGames(ctx, tc.uuidGame)

			if tc.expectedError == "" {
				if err != nil {
					t.Fatalf("Expected no error, but got: %v", err)
				}

				if game.Board != tc.expectedGame.Board {
					t.Errorf("Board: got %s, want %s", game.Board, tc.expectedGame.Board)
				}

			} else {
				if err == nil {
					t.Fatalf("Expected error containing %q, but got nil", tc.expectedError)
				}

				if !strings.Contains(strings.ToLower(err.Error()), tc.expectedError) {
					t.Errorf("Expected error to contain %q, but got: %v", tc.expectedError, err)
				}
			}

		})
	}
}

// ------------- USERS -------------

func TestInsertIntoUsers(t *testing.T) {
	db, err := NewDBPool("postgres://postgres:12345@localhost:5432/tic_tac_toe")
	if err != nil {
		t.Fatalf("Failed to connect to the database: %v", err)
	}
	defer db.pool.Close()

	ctxSetup, cancelSetup := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancelSetup()

	insertUser := userEntity{
		UUID:         uuid.New(),
		Login:        rand.Text(),
		PasswordHash: rand.Text(),
		CreateAt:     time.Now(),
	}

	err = db.insertIntoUsers(ctxSetup, insertUser)
	if err != nil {
		t.Errorf("Failed to insert to the database before testing: %v", err)
	}

	testCases := []struct {
		name          string
		user          userEntity
		expectedError string
		canceledCtx   bool
	}{
		{
			name: "OK",
			user: userEntity{
				UUID:         uuid.New(),
				Login:        rand.Text(),
				PasswordHash: rand.Text(),
				CreateAt:     time.Now(),
			},
			expectedError: "",
		},
		{
			name: "a user with this login already exists",
			user: userEntity{
				UUID:         uuid.New(),
				Login:        insertUser.Login,
				PasswordHash: rand.Text(),
				CreateAt:     time.Now(),
			},
			expectedError: domain.ErrLoginIncorrect.Error(),
		},
		{
			name: "error",
			user: userEntity{
				UUID:         uuid.New(),
				Login:        rand.Text(),
				PasswordHash: rand.Text(),
				CreateAt:     time.Now(),
			},
			expectedError: "repository: insert user with",
			canceledCtx:   true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)

			if tc.canceledCtx {
				cancel()
			} else {
				defer cancel()
			}

			err := db.insertIntoUsers(ctx, tc.user)

			if tc.expectedError == "" {
				if err != nil {
					t.Fatalf("Expected no error, but got: %v", err)
				}

				newUser, err := db.selectFromUsersWithLogin(ctx, tc.user.Login)
				if err != nil {
					t.Fatalf("selectFromUsersWithLogin got: %v, but want nil", err)
				}

				if newUser.UUID != tc.user.UUID {
					t.Errorf("UUID wrong: get %s, want %s", newUser.UUID, tc.user.UUID)
				}
				if newUser.Login != tc.user.Login {
					t.Errorf("Login wrong: get %s, want %s", newUser.Login, tc.user.Login)
				}
				if newUser.PasswordHash != tc.user.PasswordHash {
					t.Errorf("PasswordHash wrong: get %s, want %s", newUser.PasswordHash, tc.user.PasswordHash)
				}

			} else {
				if err == nil {
					t.Fatalf("Expected error containing %q, but got nil", tc.expectedError)
				}

				if !strings.Contains(strings.ToLower(err.Error()), tc.expectedError) {
					t.Errorf("Expected error to contain %q, but got: %v", tc.expectedError, err)
				}
			}

		})
	}
}

func TestSelectFromUsersWithLogin(t *testing.T) {
	db, err := NewDBPool("postgres://postgres:12345@localhost:5432/tic_tac_toe")
	if err != nil {
		t.Fatalf("Failed to connect to the database: %v", err)
	}
	defer db.pool.Close()

	insertUser := userEntity{
		UUID:         uuid.New(),
		Login:        rand.Text(),
		PasswordHash: rand.Text(),
		CreateAt:     time.Now(),
	}

	ctxSetup, cancelSetup := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancelSetup()

	err = db.insertIntoUsers(ctxSetup, insertUser)
	if err != nil {
		t.Fatalf("Error to insert: %v", err)
	}

	testCases := []struct {
		name          string
		loginUser     string
		expectedUser  userEntity
		expectedError string
		canceledCtx   bool
	}{
		{
			name:          "OK",
			loginUser:     insertUser.Login,
			expectedUser:  insertUser,
			expectedError: "",
		},
		{
			name:          "Wrong uuid game",
			loginUser:     rand.Text(),
			expectedError: domain.ErrUserNotFound.Error(),
		},
		{
			name:          "context canceled",
			loginUser:     rand.Text(),
			expectedError: "repository: select user with",
			canceledCtx:   true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)

			if tc.canceledCtx {
				cancel()
			} else {
				defer cancel()
			}

			user, err := db.selectFromUsersWithLogin(ctx, tc.loginUser)

			if tc.expectedError == "" {
				if err != nil {
					t.Fatalf("Expected no error, but got: %v", err)
				}

				if user.UUID != tc.expectedUser.UUID {
					t.Errorf("UUID wrong: get %s, want %s", user.UUID, tc.expectedUser.UUID)
				}
				if user.Login != tc.expectedUser.Login {
					t.Errorf("Login wrong: get %s, want %s", user.Login, tc.expectedUser.Login)
				}
				if user.PasswordHash != tc.expectedUser.PasswordHash {
					t.Errorf("PasswordHash wrong: get %s, want %s", user.PasswordHash, tc.expectedUser.PasswordHash)
				}

			} else {
				if err == nil {
					t.Fatalf("Expected error containing %q, but got nil", tc.expectedError)
				}

				if !strings.Contains(strings.ToLower(err.Error()), tc.expectedError) {
					t.Errorf("Expected error to contain %q, but got: %v", tc.expectedError, err)
				}
			}

		})
	}
}

func TestUpdateVersionInUser(t *testing.T) {
	db, err := NewDBPool("postgres://postgres:12345@localhost:5432/tic_tac_toe")
	if err != nil {
		t.Fatalf("Failed to connect to the database: %v", err)
	}
	defer db.pool.Close()

	insertUser := userEntity{
		UUID:         uuid.New(),
		Login:        rand.Text(),
		PasswordHash: rand.Text(),
		CreateAt:     time.Now(),
	}

	ctxSetup, cancelSetup := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancelSetup()

	err = db.insertIntoUsers(ctxSetup, insertUser)
	if err != nil {
		t.Fatalf("Error to insert test user: %v", err)
	}

	testCases := []struct {
		name            string
		uuidUser        uuid.UUID
		expectedVersion int
		expectedError   string
		cancelCtx       bool
	}{
		{
			name:            "OK: First update (0 -> 1)",
			uuidUser:        insertUser.UUID,
			expectedVersion: 1,
			expectedError:   "",
		},
		{
			name:            "OK: Second update (1 -> 2) proves increment",
			uuidUser:        insertUser.UUID,
			expectedVersion: 2,
			expectedError:   "",
		},
		{
			name:            "ErrUserNotFound: Non-existent UUID",
			uuidUser:        uuid.New(),
			expectedVersion: 0,
			expectedError:   domain.ErrUserNotFound.Error(),
		},
		{
			name:            "Context Canceled",
			uuidUser:        insertUser.UUID,
			expectedVersion: 0,
			expectedError:   "repository: update version in user",
			cancelCtx:       true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			if tc.cancelCtx {
				cancel()
			} else {
				defer cancel()
			}

			newVersion, err := db.updateVersionInUser(ctx, tc.uuidUser)

			if tc.expectedError == "" {
				if err != nil {
					t.Fatalf("Expected no error, but got: %v", err)
				}
				if newVersion != tc.expectedVersion {
					t.Errorf("Expected version %d, but got %d", tc.expectedVersion, newVersion)
				}
			} else {
				if err == nil {
					t.Fatalf("Expected error containing %q, but got nil", tc.expectedError)
				}

				if !strings.Contains(strings.ToLower(err.Error()), strings.ToLower(tc.expectedError)) {
					t.Errorf("Expected error to contain %q, but got: %v", tc.expectedError, err)
				}

				if newVersion != 0 {
					t.Errorf("Expected version 0 on error, but got %d", newVersion)
				}
			}
		})
	}
}

func TestSelectHistoryGames(t *testing.T) {
	db, err := NewDBPool("postgres://postgres:12345@localhost:5432/tic_tac_toe")
	if err != nil {
		t.Fatalf("Failed to connect to the database: %v", err)
	}
	defer db.pool.Close()

	ctxSetup, cancelSetup := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancelSetup()

	user1 := userEntity{
		UUID:         uuid.New(),
		Login:        rand.Text(),
		PasswordHash: rand.Text(),
		CreateAt:     time.Now(),
	}
	user2 := userEntity{
		UUID:         uuid.New(),
		Login:        rand.Text(),
		PasswordHash: rand.Text(),
		CreateAt:     time.Now(),
	}
	user3 := userEntity{
		UUID:         uuid.New(),
		Login:        rand.Text(),
		PasswordHash: rand.Text(),
		CreateAt:     time.Now(),
	}

	for _, u := range []userEntity{user1, user2, user3} {
		if err := db.insertIntoUsers(ctxSetup, u); err != nil {
			t.Fatalf("Error to insert test user %s: %v", u.Login, err)
		}
	}

	gamesToInsert := []struct {
		uuid       uuid.UUID
		state      string
		player1    uuid.UUID
		player2    *uuid.UUID
		winner     *uuid.UUID
		nextPlayer *uuid.UUID
	}{
		{uuid: uuid.New(), state: string(domain.StateWin), player1: user1.UUID, player2: &user2.UUID, winner: &user1.UUID, nextPlayer: &user2.UUID},
		{uuid: uuid.New(), state: string(domain.StateDraw), player1: user1.UUID, player2: &user2.UUID, winner: &uuid.Nil, nextPlayer: &uuid.Nil},
		{uuid: uuid.New(), state: string(domain.StateNextMove), player1: user1.UUID, player2: &user2.UUID, winner: &uuid.Nil, nextPlayer: &user1.UUID},   // Не должна попасть в выборку
		{uuid: uuid.New(), state: string(domain.StateNextMove), player1: user3.UUID, player2: &user2.UUID, winner: &user3.UUID, nextPlayer: &user2.UUID}, // Игра другого пользователя
	}

	for _, g := range gamesToInsert {
		_, err = db.pool.Exec(ctxSetup, `
			INSERT INTO games (uuid, board, with_computer, state, next_player, winner, uuid_player_first, uuid_player_second, update_at)
			VALUES ($1, '[]', false, $2, $3, $4, $5, $6, NOW())
		`, g.uuid, g.state, g.nextPlayer, g.winner, g.player1, g.player2)

		if err != nil {
			t.Fatalf("Error to insert test game: %v", err)
		}
	}

	testCases := []struct {
		name          string
		uuidUser      uuid.UUID
		expectedLen   int
		expectedError string
		cancelCtx     bool
	}{
		{
			name:          "OK: User has finished games (Win and Draw)",
			uuidUser:      user1.UUID,
			expectedLen:   2,
			expectedError: "",
		},
		{
			name:          "OK: User has no finished games",
			uuidUser:      user3.UUID,
			expectedLen:   0,
			expectedError: "",
		},
		{
			name:          "Err: Context Canceled",
			uuidUser:      user1.UUID,
			expectedLen:   0,
			expectedError: "repository: select games for user",
			cancelCtx:     true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			if tc.cancelCtx {
				cancel()
			} else {
				defer cancel()
			}

			games, err := db.selectHistoryGames(ctx, tc.uuidUser)

			if tc.expectedError == "" {
				if err != nil {
					t.Fatalf("Expected no error, but got: %v", err)
				}
				if len(games) != tc.expectedLen {
					t.Errorf("Expected %d games, but got %d", tc.expectedLen, len(games))
				}

				for _, game := range games {
					if game.State != domain.StateWin && game.State != domain.StateDraw {
						t.Errorf("Expected game state to be Win or Draw, but got: %s", game.State)
					}
				}
			} else {
				if err == nil {
					t.Fatalf("Expected error containing %q, but got nil", tc.expectedError)
				}

				if !strings.Contains(strings.ToLower(err.Error()), strings.ToLower(tc.expectedError)) {
					t.Errorf("Expected error to contain %q, but got: %v", tc.expectedError, err)
				}

				if len(games) != 0 {
					t.Errorf("Expected 0 games on error, but got %d", len(games))
				}
			}
		})
	}
}

func TestSelectLeaders(t *testing.T) {
	db, err := NewDBPool("postgres://postgres:12345@localhost:5432/tic_tac_toe")
	if err != nil {
		t.Fatalf("Failed to connect to the database: %v", err)
	}
	defer db.pool.Close()

	ctxSetup, cancelSetup := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancelSetup()

	testUser := userEntity{
		UUID:         uuid.New(),
		Login:        "test_leader_" + rand.Text(),
		PasswordHash: rand.Text(),
		CreateAt:     time.Now(),
	}

	if err := db.insertIntoUsers(ctxSetup, testUser); err != nil {
		t.Fatalf("Error to insert test user: %v", err)
	}

	insertGame := func(state string, p1, p2 *uuid.UUID, winner *uuid.UUID) {
		_, err = db.pool.Exec(ctxSetup, `
			INSERT INTO games (uuid, board, with_computer, state, next_player, winner, uuid_player_first, uuid_player_second, update_at)
			VALUES ($1, '[]', false, $2, $3, $4, $5, $6, NOW())
		`, uuid.New(), state, nil, winner, p1, p2)
		if err != nil {
			t.Fatalf("Error to insert test game: %v", err)
		}
	}

	insertGame(string(domain.StateWin), &testUser.UUID, nil, &testUser.UUID)
	insertGame(string(domain.StateWin), &testUser.UUID, nil, &testUser.UUID)
	insertGame(string(domain.StateDraw), &testUser.UUID, nil, nil)

	testCases := []struct {
		name             string
		limit            int
		checkFunc        func(t *testing.T, leaders []leader, err error)
		expectedErrorMsg string
		cancelCtx        bool
	}{
		{
			name:  "OK: Correct ratio calculation for specific user",
			limit: 10000,
			checkFunc: func(t *testing.T, leaders []leader, err error) {
				if err != nil {
					t.Fatalf("Expected no error, but got: %v", err)
				}

				var found bool
				var actualRatio float32

				for _, l := range leaders {
					if l.UUID == testUser.UUID {
						found = true
						actualRatio = l.Ratio
						break
					}
				}

				if !found {
					t.Errorf("Expected to find test user %s in leaders list, but didn't. Total leaders returned: %d", testUser.Login, len(leaders))
				}

				if actualRatio < 1.99 || actualRatio > 2.01 {
					t.Errorf("Expected ratio to be ~2.00, but got %v", actualRatio)
				}
			},
		},
		{
			name:  "OK: Respects LIMIT parameter",
			limit: 1,
			checkFunc: func(t *testing.T, leaders []leader, err error) {
				if err != nil {
					t.Fatalf("Expected no error, but got: %v", err)
				}
				if len(leaders) > 1 {
					t.Errorf("Expected at most 1 leader due to LIMIT 1, but got %d", len(leaders))
				}
			},
		},
		{
			name:  "OK: Limit 0 returns empty slice",
			limit: 0,
			checkFunc: func(t *testing.T, leaders []leader, err error) {
				if err != nil {
					t.Fatalf("Expected no error, but got: %v", err)
				}
				if len(leaders) != 0 {
					t.Errorf("Expected 0 leaders for limit 0, but got %d", len(leaders))
				}
			},
		},
		{
			name:             "Err: Context Canceled",
			limit:            5,
			expectedErrorMsg: "repository: select leaders",
			cancelCtx:        true,
			checkFunc: func(t *testing.T, leaders []leader, err error) {
				if err == nil {
					t.Fatalf("Expected error containing %q, but got nil", "repository: select leaders")
				}
				if !strings.Contains(strings.ToLower(err.Error()), strings.ToLower("repository: select leaders")) {
					t.Errorf("Expected error to contain %q, but got: %v", "repository: select leaders", err)
				}
				if len(leaders) != 0 {
					t.Errorf("Expected 0 leaders on error, but got %d", len(leaders))
				}
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			if tc.cancelCtx {
				cancel()
			} else {
				defer cancel()
			}

			leaders, err := db.selectLeaders(ctx, tc.limit)
			tc.checkFunc(t, leaders, err)
		})
	}
}
