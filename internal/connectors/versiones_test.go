package connectors_test

import (
	"testing"

	"diagramas/internal/connectors"
)

// 013 T002 (D-013-3, RF-123): versiones de servidor admitidas.

func TestVersionesAdmitidas(t *testing.T) {
	casos := []struct {
		motor   connectors.Motor
		version string
		admit   bool
	}{
		{connectors.MotorPostgres, "180001", true},
		{connectors.MotorPostgres, "150020", true},
		{connectors.MotorPostgres, "190000", true},
		{connectors.MotorPostgres, "140025", false},
		{connectors.MotorPostgres, "90624", false},
		{connectors.MotorPostgres, "basura", false},
		{connectors.MotorSQLServer, "16.0.4135.4", true},
		{connectors.MotorSQLServer, "14.0.3456.2", true},
		{connectors.MotorSQLServer, "17.0.1000.7", true},
		{connectors.MotorSQLServer, "13.0.6300.2", false},
		{connectors.MotorSQLServer, "", false},
		{connectors.MotorMySQL, "8.4.3", true},
		{connectors.MotorMySQL, "9.7.0", true},
		{connectors.MotorMySQL, "8.0.46", false},
		{connectors.MotorMySQL, "9.5.0", false},
		{connectors.MotorMySQL, "11.8.2-MariaDB-ubu2404", true},
		{connectors.MotorMariaDB, "11.8.2-MariaDB-ubu2404", true},
		{connectors.MotorMariaDB, "5.5.5-10.11.9-MariaDB", true},
		{connectors.MotorMariaDB, "10.6.20-MariaDB", false},
		{connectors.MotorMariaDB, "12.1.2-MariaDB", false},
		{connectors.MotorMariaDB, "8.4.3", true},
		{connectors.MotorSQLite, "3.54.1", true},
		{connectors.MotorODBC, "lo que sea", true},
	}
	for _, c := range casos {
		if got := connectors.VersionAdmitida(c.motor, c.version); got != c.admit {
			t.Errorf("%s %q: %v, esperado %v", c.motor, c.version, got, c.admit)
		}
	}
}
