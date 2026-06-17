<p align="center">
  <a href="https://go.dev/" target="blank"><img src="https://go.dev/blog/go-brand/Go-Logo/SVG/Go-Logo_Blue.svg" width="120" alt="Go Logo" /></a>
</p>
<h1 align="center">Simple Go CRUD API</h1>
<p align="center">
  A simple REST API for user management, built using the <a href="https://go.dev/" target="_blank">Go</a> standard library (net/http).
</p>

## Features
- ✅ REST API using the built-in `net/http` package
- ✅ PostgreSQL database using the `lib/pq` driver
- ✅ User CRUD (Create, Read, Update, Delete)
- ✅ Soft Delete feature using the `deleted_at` column
- ✅ Consistent JSON response format
- ✅ Simple input validation (name & email are required)

## Prerequisites
- Go 1.22+ installed
- PostgreSQL

## Installation
```bash
cd go-api
# Initialize module
go mod init go-api
# Install postgres driver
go get github.com/lib/pq
```