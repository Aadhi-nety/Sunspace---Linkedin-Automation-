package storage

import (
	"database/sql"
	"fmt"

	_ "github.com/mattn/go-sqlite3"
)

type Repository interface {
	SaveProfile(profile Profile) error
	GetProfileByURL(url string) (*Profile, error)
	GetProfilesByStatus(connected bool) ([]Profile, error)
	SaveConnection(connection Connection) error
	GetSentConnectionsToday() ([]Connection, error)
	GetNewConnections() ([]Connection, error)
	GetConnectionByProfileID(profileID int) (*Connection, error)
	SaveMessage(message Message) error
	GetMessagesByConnectionID(connectionID int) ([]Message, error)
	LogActivity(action, target string, success bool, errorMsg string) error
	Close() error
}

type SQLiteRepository struct {
	db *sql.DB
}

func NewSQLiteRepository(path string) (*SQLiteRepository, error) {
	if path == "" {
		path = "linkedin_automation.db"
	}

	db, err := sql.Open("sqlite3", path)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	repo := &SQLiteRepository{db: db}
	if err := repo.initTables(); err != nil {
		db.Close()
		return nil, err
	}

	return repo, nil
}

func (r *SQLiteRepository) initTables() error {
	queries := []string{
		`CREATE TABLE IF NOT EXISTS profiles (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			name TEXT NOT NULL,
			headline TEXT,
			location TEXT,
			url TEXT UNIQUE NOT NULL,
			company TEXT,
			title TEXT,
			searched TIMESTAMP,
			connected BOOLEAN DEFAULT FALSE,
			connection_sent TIMESTAMP,
			follow_up_sent BOOLEAN DEFAULT FALSE,
			follow_up_sent_at TIMESTAMP,
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		)`,

		`CREATE TABLE IF NOT EXISTS connections (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			profile_id INTEGER,
			profile_url TEXT,
			profile_name TEXT,
			company TEXT,
			title TEXT,
			status TEXT NOT NULL,
			note TEXT,
			sent_at TIMESTAMP,
			accepted_at TIMESTAMP,
			follow_up_sent BOOLEAN DEFAULT FALSE,
			follow_up_sent_at TIMESTAMP,
			FOREIGN KEY (profile_id) REFERENCES profiles (id)
		)`,

		`CREATE TABLE IF NOT EXISTS messages (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			connection_id INTEGER,
			content TEXT NOT NULL,
			sent_at TIMESTAMP,
			read BOOLEAN DEFAULT FALSE,
			is_response BOOLEAN DEFAULT FALSE,
			FOREIGN KEY (connection_id) REFERENCES connections (id)
		)`,

		`CREATE TABLE IF NOT EXISTS activity_log (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			action TEXT NOT NULL,
			target TEXT,
			success BOOLEAN,
			error TEXT,
			timestamp TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		)`,

		`CREATE INDEX IF NOT EXISTS idx_profiles_url ON profiles(url)`,
		`CREATE INDEX IF NOT EXISTS idx_profiles_connected ON profiles(connected)`,
		`CREATE INDEX IF NOT EXISTS idx_profiles_connection_sent ON profiles(connection_sent)`,
		`CREATE INDEX IF NOT EXISTS idx_connections_sent_at ON connections(sent_at)`,
		`CREATE INDEX IF NOT EXISTS idx_connections_status ON connections(status)`,
		`CREATE INDEX IF NOT EXISTS idx_messages_connection_id ON messages(connection_id)`,
		`CREATE INDEX IF NOT EXISTS idx_activity_log_timestamp ON activity_log(timestamp)`,
	}

	for _, query := range queries {
		if _, err := r.db.Exec(query); err != nil {
			return fmt.Errorf("failed to create table: %w", err)
		}
	}

	return nil
}

func (r *SQLiteRepository) SaveProfile(profile Profile) error {
	query := `INSERT OR REPLACE INTO profiles 
			  (name, headline, location, url, company, title, searched, connected, connection_sent, follow_up_sent, follow_up_sent_at) 
			  VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`

	_, err := r.db.Exec(query,
		profile.Name,
		profile.Headline,
		profile.Location,
		profile.URL,
		profile.Company,
		profile.Title,
		profile.Searched,
		profile.Connected,
		profile.ConnectionSent,
		profile.FollowUpSent,
		profile.FollowUpSentAt,
	)

	return err
}

func (r *SQLiteRepository) GetProfileByURL(url string) (*Profile, error) {
	query := `SELECT id, name, headline, location, url, company, title, searched, connected, connection_sent, follow_up_sent, follow_up_sent_at 
			  FROM profiles WHERE url = ?`

	row := r.db.QueryRow(query, url)
	var profile Profile
	err := row.Scan(
		&profile.ID,
		&profile.Name,
		&profile.Headline,
		&profile.Location,
		&profile.URL,
		&profile.Company,
		&profile.Title,
		&profile.Searched,
		&profile.Connected,
		&profile.ConnectionSent,
		&profile.FollowUpSent,
		&profile.FollowUpSentAt,
	)

	if err == sql.ErrNoRows {
		return nil, nil
	}

	return &profile, err
}

func (r *SQLiteRepository) GetProfilesByStatus(connected bool) ([]Profile, error) {
	query := `SELECT id, name, headline, location, url, company, title, searched, connected, connection_sent 
			  FROM profiles WHERE connected = ? ORDER BY searched DESC`

	rows, err := r.db.Query(query, connected)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var profiles []Profile
	for rows.Next() {
		var profile Profile
		err := rows.Scan(
			&profile.ID,
			&profile.Name,
			&profile.Headline,
			&profile.Location,
			&profile.URL,
			&profile.Company,
			&profile.Title,
			&profile.Searched,
			&profile.Connected,
			&profile.ConnectionSent,
		)
		if err != nil {
			return nil, err
		}
		profiles = append(profiles, profile)
	}

	return profiles, nil
}

func (r *SQLiteRepository) SaveConnection(connection Connection) error {
	query := `INSERT INTO connections 
			  (profile_id, profile_url, profile_name, company, title, status, note, sent_at) 
			  VALUES (?, ?, ?, ?, ?, ?, ?, ?)`

	_, err := r.db.Exec(query,
		connection.ProfileID,
		connection.ProfileURL,
		connection.ProfileName,
		connection.Company,
		connection.Title,
		connection.Status,
		connection.Note,
		connection.SentAt,
	)

	return err
}

func (r *SQLiteRepository) GetSentConnectionsToday() ([]Connection, error) {
	query := `SELECT c.* 
			  FROM connections c 
			  WHERE DATE(c.sent_at) = DATE('now') 
			  AND c.status = 'pending'`

	rows, err := r.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var connections []Connection
	for rows.Next() {
		var conn Connection
		err := rows.Scan(
			&conn.ID,
			&conn.ProfileID,
			&conn.ProfileURL,
			&conn.ProfileName,
			&conn.Company,
			&conn.Title,
			&conn.Status,
			&conn.Note,
			&conn.SentAt,
			&conn.AcceptedAt,
			&conn.FollowUpSent,
			&conn.FollowUpSentAt,
		)
		if err != nil {
			return nil, err
		}
		connections = append(connections, conn)
	}

	return connections, nil
}

func (r *SQLiteRepository) GetNewConnections() ([]Connection, error) {
	query := `SELECT c.* 
			  FROM connections c 
			  WHERE c.status = 'accepted' 
			  AND c.follow_up_sent = FALSE 
			  AND c.accepted_at IS NOT NULL 
			  ORDER BY c.accepted_at DESC`

	rows, err := r.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var connections []Connection
	for rows.Next() {
		var conn Connection
		err := rows.Scan(
			&conn.ID,
			&conn.ProfileID,
			&conn.ProfileURL,
			&conn.ProfileName,
			&conn.Company,
			&conn.Title,
			&conn.Status,
			&conn.Note,
			&conn.SentAt,
			&conn.AcceptedAt,
			&conn.FollowUpSent,
			&conn.FollowUpSentAt,
		)
		if err != nil {
			return nil, err
		}
		connections = append(connections, conn)
	}

	return connections, nil
}

func (r *SQLiteRepository) GetConnectionByProfileID(profileID int) (*Connection, error) {
	query := `SELECT * FROM connections WHERE profile_id = ? ORDER BY sent_at DESC LIMIT 1`

	row := r.db.QueryRow(query, profileID)
	var conn Connection
	err := row.Scan(
		&conn.ID,
		&conn.ProfileID,
		&conn.ProfileURL,
		&conn.ProfileName,
		&conn.Company,
		&conn.Title,
		&conn.Status,
		&conn.Note,
		&conn.SentAt,
		&conn.AcceptedAt,
		&conn.FollowUpSent,
		&conn.FollowUpSentAt,
	)

	if err == sql.ErrNoRows {
		return nil, nil
	}

	return &conn, err
}

func (r *SQLiteRepository) SaveMessage(message Message) error {
	query := `INSERT INTO messages (connection_id, content, sent_at, read, is_response) 
			  VALUES (?, ?, ?, ?, ?)`

	_, err := r.db.Exec(query,
		message.ConnectionID,
		message.Content,
		message.SentAt,
		message.Read,
		message.IsResponse,
	)

	return err
}

func (r *SQLiteRepository) GetMessagesByConnectionID(connectionID int) ([]Message, error) {
	query := `SELECT * FROM messages WHERE connection_id = ? ORDER BY sent_at`

	rows, err := r.db.Query(query, connectionID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var messages []Message
	for rows.Next() {
		var msg Message
		err := rows.Scan(
			&msg.ID,
			&msg.ConnectionID,
			&msg.Content,
			&msg.SentAt,
			&msg.Read,
			&msg.IsResponse,
		)
		if err != nil {
			return nil, err
		}
		messages = append(messages, msg)
	}

	return messages, nil
}

func (r *SQLiteRepository) LogActivity(action, target string, success bool, errorMsg string) error {
	query := `INSERT INTO activity_log (action, target, success, error) VALUES (?, ?, ?, ?)`

	_, err := r.db.Exec(query, action, target, success, errorMsg)
	return err
}

func (r *SQLiteRepository) Close() error {
	return r.db.Close()
}
