package tests

import (
    "os"
    "path/filepath"
    "strings"
    "testing"
)

func TestSoftDeleteQueriesContainIsDeletedFilters(t *testing.T) {
    root, err := os.Getwd()
    if err != nil {
        t.Fatalf("failed to get working directory: %v", err)
    }

    base := filepath.Clean(filepath.Join(root, "..", ".."))

    filterChecks := map[string][]string{
        "db/query/users.sql": {
            "WHERE id = $1 AND is_deleted = false",
            "WHERE email = $1 AND is_deleted = false",
            "SET is_deleted = true",
        },
        "db/query/departments.sql": {
            "WHERE id = $1::uuid AND is_deleted = false",
            "SET is_deleted = true",
        },
        "db/query/sections.sql": {
            "WHERE id = $1::uuid AND is_deleted = false",
            "SET is_deleted = true",
        },
        "db/query/subjects.sql": {
            "WHERE id = $1::uuid AND is_deleted = false",
            "SET is_deleted = true",
        },
        "db/query/day_orders.sql": {
            "WHERE id = $1 AND is_deleted = false",
            "SET is_deleted = true",
        },
        "db/query/periods.sql": {
            "WHERE id = $1 AND is_deleted = false",
            "SET is_deleted = true",
        },
        "db/query/on_duty_requests.sql": {
            "WHERE id = $1 AND is_deleted = false",
            "SET is_deleted = true",
        },
        "db/query/leave_requests.sql": {
            "WHERE id = $1 AND is_deleted = false",
            "SET is_deleted = true",
        },
        "db/query/substitutions.sql": {
            "WHERE id = $1 AND is_deleted = false",
            "SET is_deleted = true",
        },
        "db/query/faculty_subjects.sql": {
            "WHERE id = $1::uuid AND is_deleted = false",
            "SET is_deleted = true",
        },
    }

    for relPath, substrings := range filterChecks {
        path := filepath.Join(base, relPath)
        content, err := os.ReadFile(path)
        if err != nil {
            t.Fatalf("failed to read %s: %v", relPath, err)
        }

        text := string(content)
        for _, sub := range substrings {
            if !strings.Contains(text, sub) {
                t.Errorf("%s is missing expected snippet %q", relPath, sub)
            }
        }
    }
}
