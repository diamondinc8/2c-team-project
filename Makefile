db_login:
	psql "postgresql://admin:${DB_PASSWORD}@127.0.0.1:5432/2c_team_project?sslmode=disable"
