package seed

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/google/uuid"
)

// Result reports how many records were created during the seed run
type Result struct {
	RoomTypesCreated      int
	RoomsCreated          int
	OperatingHoursCreated int
	TimeSlotsCreated      int
	StaffAdminCreated     int
	AlreadySeeded         bool
}

// Run seeds the pilot database idempotently according to ISSUE-4 specification
func Run(ctx context.Context, db *sql.DB) (*Result, error) {
	res := &Result{}

	// 1. Seed room_types (1 room type, capacity 4, rate 35000 Satang)
	var roomTypeID string
	var currentRate int
	err := db.QueryRowContext(ctx, "SELECT id, hourly_rate FROM room_types WHERE capacity = 4 LIMIT 1;").Scan(&roomTypeID, &currentRate)
	if err == sql.ErrNoRows {
		roomTypeID = uuid.New().String()
		_, err = db.ExecContext(ctx, `
			INSERT INTO room_types (id, capacity, hourly_rate)
			VALUES ($1, 4, 35000);
		`, roomTypeID)
		if err != nil {
			return nil, fmt.Errorf("failed to seed room_types: %w", err)
		}
		res.RoomTypesCreated++
	} else if err != nil {
		return nil, fmt.Errorf("failed to check room_types: %w", err)
	} else if currentRate != 35000 {
		_, err = db.ExecContext(ctx, `UPDATE room_types SET hourly_rate = 35000 WHERE id = $1;`, roomTypeID)
		if err != nil {
			return nil, fmt.Errorf("failed to align room_types hourly_rate: %w", err)
		}
	}

	// 2. Seed rooms (1 room, room_number = 'ROOM-01', status = 'AVAILABLE')
	var roomID string
	err = db.QueryRowContext(ctx, "SELECT id FROM rooms WHERE room_number = 'ROOM-01' LIMIT 1;").Scan(&roomID)
	if err == sql.ErrNoRows {
		roomID = uuid.New().String()
		_, err = db.ExecContext(ctx, `
			INSERT INTO rooms (id, room_type_id, room_number, status)
			VALUES ($1, $2, 'ROOM-01', 'AVAILABLE');
		`, roomID, roomTypeID)
		if err != nil {
			return nil, fmt.Errorf("failed to seed rooms: %w", err)
		}
		res.RoomsCreated++
	} else if err != nil {
		return nil, fmt.Errorf("failed to check rooms: %w", err)
	}

	// 3. Seed operating_hours (7 rows: days 0-6, opens = 18:00, closes = 00:00, is_closed = false)
	for day := 0; day <= 6; day++ {
		var id string
		var openTime, closeTime sql.NullString
		err = db.QueryRowContext(ctx, "SELECT id, open_time, close_time FROM operating_hours WHERE day_of_week = $1 LIMIT 1;", day).Scan(&id, &openTime, &closeTime)
		if err == sql.ErrNoRows {
			_, err = db.ExecContext(ctx, `
				INSERT INTO operating_hours (day_of_week, open_time, close_time, is_closed)
				VALUES ($1, '18:00:00', '00:00:00', FALSE);
			`, day)
			if err != nil {
				return nil, fmt.Errorf("failed to seed operating_hours for day %d: %w", day, err)
			}
			res.OperatingHoursCreated++
		} else if err != nil {
			return nil, fmt.Errorf("failed to check operating_hours for day %d: %w", day, err)
		} else if !openTime.Valid || openTime.String != "18:00:00" || !closeTime.Valid || (closeTime.String != "00:00:00" && closeTime.String != "24:00:00") {
			_, err = db.ExecContext(ctx, `
				UPDATE operating_hours
				SET open_time = '18:00:00', close_time = '00:00:00', is_closed = FALSE
				WHERE id = $1;
			`, id)
			if err != nil {
				return nil, fmt.Errorf("failed to align operating_hours for day %d: %w", day, err)
			}
		}
	}

	// 4. Seed time_slots (hourly slots between 18:00 and 00:00)
	slots := []struct {
		start string
		end   string
	}{
		{"18:00:00", "19:00:00"},
		{"19:00:00", "20:00:00"},
		{"20:00:00", "21:00:00"},
		{"21:00:00", "22:00:00"},
		{"22:00:00", "23:00:00"},
		{"23:00:00", "00:00:00"},
	}

	for _, slot := range slots {
		var id string
		err = db.QueryRowContext(ctx, "SELECT id FROM time_slots WHERE start_time = $1 AND end_time = $2 LIMIT 1;", slot.start, slot.end).Scan(&id)
		if err == sql.ErrNoRows {
			_, err = db.ExecContext(ctx, `
				INSERT INTO time_slots (start_time, end_time)
				VALUES ($1, $2);
			`, slot.start, slot.end)
			if err != nil {
				return nil, fmt.Errorf("failed to seed time_slot %s-%s: %w", slot.start, slot.end, err)
			}
			res.TimeSlotsCreated++
		} else if err != nil {
			return nil, fmt.Errorf("failed to check time_slot: %w", err)
		}
	}

	// 5. Seed staff (Exactly ONE staff admin on the allow-list)
	var adminCount int
	err = db.QueryRowContext(ctx, "SELECT COUNT(*) FROM staff WHERE role = 'ADMIN';").Scan(&adminCount)
	if err != nil {
		return nil, fmt.Errorf("failed to check staff admins: %w", err)
	}

	if adminCount == 0 {
		_, err = db.ExecContext(ctx, `
			INSERT INTO staff (id, google_user_id, email, full_name, role)
			VALUES ($1, 'google_admin_pilot_001', 'admin@roleplay-ari.local', 'Staff Admin', 'ADMIN');
		`, uuid.New().String())
		if err != nil {
			return nil, fmt.Errorf("failed to seed staff admin: %w", err)
		}
		res.StaffAdminCreated++
	}

	totalCreated := res.RoomTypesCreated + res.RoomsCreated + res.OperatingHoursCreated + res.TimeSlotsCreated + res.StaffAdminCreated
	if totalCreated == 0 {
		res.AlreadySeeded = true
	}

	return res, nil
}
