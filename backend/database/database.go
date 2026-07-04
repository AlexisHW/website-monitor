package database

import (
    "database/sql"
    "encoding/json"
    "log"
    "time"
    _ "modernc.org/sqlite"
)

type Host struct {
    ID            int64     `json:"id"`
    URL           string    `json:"url"`
    Name          string    `json:"name"`
    CheckInterval int       `json:"check_interval"`
    IsActive      bool      `json:"is_active"`
    CreatedAt     time.Time `json:"created_at"`
    UpdatedAt     time.Time `json:"updated_at"`
}

type Status struct {
    ID           int64     `json:"id"`
    HostID       int64     `json:"host_id"`
    Status       bool      `json:"status"`
    StatusCode   int       `json:"status_code"`
    ResponseTime int64     `json:"response_time"`
    Message      string    `json:"message"`
    CheckedAt    time.Time `json:"checked_at"`
}

type Incident struct {
    ID         int64      `json:"id"`
    HostID     int64      `json:"host_id"`
    StartedAt  time.Time  `json:"started_at"`
    EndedAt    sql.NullTime `json:"ended_at"`
    StatusCode int        `json:"status_code"`
    Message    string     `json:"message"`
    Duration   int64      `json:"duration"`
}

func (i Incident) MarshalJSON() ([]byte, error) {
    type Alias struct {
        ID         int64     `json:"id"`
        HostID     int64     `json:"host_id"`
        StartedAt  time.Time `json:"started_at"`
        EndedAt    interface{} `json:"ended_at"`
        StatusCode int       `json:"status_code"`
        Message    string    `json:"message"`
        Duration   int64     `json:"duration"`
    }

    var endedAt interface{}
    if i.EndedAt.Valid {
        endedAt = i.EndedAt.Time.Format("2006-01-02T15:04:05Z07:00")
    } else {
        endedAt = nil
    }

    return json.Marshal(&Alias{
        ID:         i.ID,
        HostID:     i.HostID,
        StartedAt:  i.StartedAt,
        EndedAt:    endedAt,
        StatusCode: i.StatusCode,
        Message:    i.Message,
        Duration:   i.Duration,
    })
}

func InitDB(dbPath string) (*sql.DB, error) {
    db, err := sql.Open("sqlite", dbPath)
    if err != nil {
        return nil, err
    }
    
    if err := db.Ping(); err != nil {
        return nil, err
    }
    
    queries := []string{
        `CREATE TABLE IF NOT EXISTS hosts (
            id INTEGER PRIMARY KEY AUTOINCREMENT,
            url TEXT NOT NULL,
            name TEXT NOT NULL,
            check_interval INTEGER DEFAULT 300,
            is_active BOOLEAN DEFAULT 1,
            created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
            updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
        )`,
        `CREATE TABLE IF NOT EXISTS statuses (
            id INTEGER PRIMARY KEY AUTOINCREMENT,
            host_id INTEGER NOT NULL,
            status BOOLEAN NOT NULL,
            status_code INTEGER,
            response_time INTEGER,
            message TEXT,
            checked_at DATETIME DEFAULT CURRENT_TIMESTAMP,
            FOREIGN KEY (host_id) REFERENCES hosts(id)
        )`,
        `CREATE TABLE IF NOT EXISTS incidents (
            id INTEGER PRIMARY KEY AUTOINCREMENT,
            host_id INTEGER NOT NULL,
            started_at DATETIME NOT NULL,
            ended_at DATETIME,
            status_code INTEGER,
            message TEXT,
            duration INTEGER,
            FOREIGN KEY (host_id) REFERENCES hosts(id)
        )`,
        `CREATE INDEX IF NOT EXISTS idx_statuses_host_id ON statuses(host_id)`,
        `CREATE INDEX IF NOT EXISTS idx_statuses_checked_at ON statuses(checked_at)`,
        `CREATE INDEX IF NOT EXISTS idx_incidents_host_id ON incidents(host_id)`,
        `CREATE INDEX IF NOT EXISTS idx_incidents_ended_at ON incidents(ended_at)`,
    }
    
    for _, query := range queries {
        if _, err := db.Exec(query); err != nil {
            return nil, err
        }
    }
    
    log.Println("✅ Database initialized")
    return db, nil
}

func CreateHost(db *sql.DB, host *Host) error {
    _, err := db.Exec(`INSERT INTO hosts (url, name, check_interval, is_active, created_at, updated_at)
              VALUES (?, ?, ?, ?, ?, ?)`,
              host.URL, host.Name, host.CheckInterval, host.IsActive, time.Now(), time.Now())
    return err
}

func GetHosts(db *sql.DB) ([]Host, error) {
    rows, err := db.Query(`SELECT id, url, name, check_interval, is_active, created_at, updated_at 
                          FROM hosts ORDER BY created_at DESC`)
    if err != nil {
        return nil, err
    }
    defer rows.Close()
    
    var hosts []Host
    for rows.Next() {
        var h Host
        if err := rows.Scan(&h.ID, &h.URL, &h.Name, &h.CheckInterval, 
                           &h.IsActive, &h.CreatedAt, &h.UpdatedAt); err != nil {
            return nil, err
        }
        hosts = append(hosts, h)
    }
    return hosts, nil
}

func GetHost(db *sql.DB, id int64) (*Host, error) {
    var h Host
    err := db.QueryRow(`SELECT id, url, name, check_interval, is_active, created_at, updated_at 
                       FROM hosts WHERE id = ?`, id).Scan(
        &h.ID, &h.URL, &h.Name, &h.CheckInterval, &h.IsActive, &h.CreatedAt, &h.UpdatedAt)
    if err != nil {
        return nil, err
    }
    return &h, nil
}

func UpdateHost(db *sql.DB, host *Host) error {
    _, err := db.Exec(`UPDATE hosts SET url=?, name=?, check_interval=?, is_active=?, updated_at=? WHERE id=?`,
                      host.URL, host.Name, host.CheckInterval, host.IsActive, time.Now(), host.ID)
    return err
}

func DeleteHost(db *sql.DB, id int64) error {
    _, err := db.Exec(`DELETE FROM hosts WHERE id = ?`, id)
    return err
}

func CreateStatus(db *sql.DB, status *Status) error {
    _, err := db.Exec(`INSERT INTO statuses (host_id, status, status_code, response_time, message, checked_at)
              VALUES (?, ?, ?, ?, ?, ?)`,
              status.HostID, status.Status, status.StatusCode,
              status.ResponseTime, status.Message, status.CheckedAt)
    return err
}

func GetRecentStatus(db *sql.DB, hostID int64, limit int) ([]Status, error) {
    rows, err := db.Query(`SELECT id, host_id, status, status_code, response_time, message, checked_at 
                          FROM statuses WHERE host_id = ? ORDER BY checked_at DESC LIMIT ?`, 
                          hostID, limit)
    if err != nil {
        return nil, err
    }
    defer rows.Close()
    
    var statuses []Status
    for rows.Next() {
        var s Status
        if err := rows.Scan(&s.ID, &s.HostID, &s.Status, &s.StatusCode, 
                           &s.ResponseTime, &s.Message, &s.CheckedAt); err != nil {
            return nil, err
        }
        statuses = append(statuses, s)
    }
    return statuses, nil
}

func CreateIncident(db *sql.DB, incident *Incident) error {
    _, err := db.Exec(`INSERT INTO incidents (host_id, started_at, ended_at, status_code, message, duration)
              VALUES (?, ?, ?, ?, ?, ?)`,
              incident.HostID, incident.StartedAt, incident.EndedAt,
              incident.StatusCode, incident.Message, incident.Duration)
    return err
}

func UpdateIncident(db *sql.DB, id int64, endedAt time.Time, duration int64) error {
    _, err := db.Exec(`UPDATE incidents SET ended_at=?, duration=? WHERE id=?`, endedAt, duration, id)
    return err
}

func GetIncidents(db *sql.DB, hostID int64, limit int) ([]Incident, error) {
    rows, err := db.Query(`SELECT id, host_id, started_at, ended_at, status_code, message, duration 
                          FROM incidents WHERE host_id = ? AND ended_at IS NULL ORDER BY started_at DESC LIMIT ?`, 
                          hostID, limit)
    if err != nil {
        return nil, err
    }
    defer rows.Close()
    
    var incidents []Incident
    for rows.Next() {
        var i Incident
        if err := rows.Scan(&i.ID, &i.HostID, &i.StartedAt, &i.EndedAt, 
                           &i.StatusCode, &i.Message, &i.Duration); err != nil {
            return nil, err
        }
        incidents = append(incidents, i)
    }
    return incidents, nil
}

func GetAllIncidents(db *sql.DB, hostID int64, limit int) ([]Incident, error) {
    rows, err := db.Query(`SELECT id, host_id, started_at, ended_at, status_code, message, duration 
                          FROM incidents WHERE host_id = ? ORDER BY started_at DESC LIMIT ?`, 
                          hostID, limit)
    if err != nil {
        return nil, err
    }
    defer rows.Close()
    
    var incidents []Incident
    for rows.Next() {
        var i Incident
        if err := rows.Scan(&i.ID, &i.HostID, &i.StartedAt, &i.EndedAt, 
                           &i.StatusCode, &i.Message, &i.Duration); err != nil {
            return nil, err
        }
        incidents = append(incidents, i)
    }
    return incidents, nil
}

func GetAvailabilityStats(db *sql.DB, hostID int64, days int) (float64, error) {
    since := time.Now().AddDate(0, 0, -days)
    var total int
    var up int
    
    err := db.QueryRow(`SELECT COUNT(*), SUM(CASE WHEN status = 1 THEN 1 ELSE 0 END) 
                       FROM statuses WHERE host_id = ? AND checked_at > ?`, 
                       hostID, since).Scan(&total, &up)
    if err != nil {
        return 0, err
    }
    
    if total == 0 {
        return 100.0, nil
    }
    
    return float64(up) / float64(total) * 100, nil
}