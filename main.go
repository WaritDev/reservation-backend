package main

import "reservation-backend/cmd"

// @title           Room Reservation Multi-Tenant Backend Engine
// @version         1.0.0
// @description     Hourly Room Reservation Backend Engine with Single-Deployment Multi-Tenancy.
// @termsOfService  http://swagger.io/terms/

// @contact.name    API Support
// @contact.email   support@reservation.local

// @license.name    Apache 2.0
// @license.url     http://www.apache.org/licenses/LICENSE-2.0.html

// @host      localhost:8081
// @BasePath  /
// @schemes   http https

func main() {
	cmd.Execute()
}
