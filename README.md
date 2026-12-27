# aggreGator 🐊

aggreGator is a command-line RSS feed aggregator.

## Features

- Add RSS feeds from across the internet to be collected.
- Store the collected posts in a PostgreSQL database.
- Follow and unfollow RSS feeds that other users have added
- View summaries of the aggregated posts in the terminal, with a link to the full post.

## Requirements

- [Go](https://webinstall.dev/golang/)
- [PostgreSQL](https://www.postgresql.org/download/)
- [Goose](https://github.com/pressly/goose)

## Setup

### Install

Clone this repository. You'll need it for setting up the gator database schema:

`git clone https://github.com/maxperezt/gator.git`

Install the gator binary in your $GOPATH/bin directory:

`go install github.com/maxperezt/gator@latest`

> [!NOTE]
> Make sure `$(go env GOPATH)/bin` is in your `PATH` so you can run `gator` from anywhere.

Create the gator config file in your home directory:

`~/.gatorconfig.json`.

### Database

Add your connection string to `.gatorconfig.json`:

```json
{
  "db_url": "postgres://username:password@host:port/database?sslmode=disable"
}
```

Build your gator db schema with Goose. 

Set up the following enviroment variables:

```sh
export GOOSE_DRIVER=postgres
export GOOSE_DBSTRING=postgres://username:password@host:port/database?sslmode=disable
export GOOSE_MIGRATION_DIR=<gator-path>/sql/schema
```

Build the full gator database schema with 

`goose up`

### Register Your First User

Use the `gator register` command to register your first user:

`gator register maxperezt`

Registering your first user will finish setting up your `.gatorconfig.json` as it will add the user to the config file automatically.

```json
{
  "db_url": "postgres://username:password@host:port/database?sslmode=disable",
  "current_user_name": "maxperezt"
}
```

## Commands

- `gator register <username>`: adds a new user to the database.
- `gator login <username>`: sets the current user in the config.
- `gator users`: lists all the users in the database and indicates the currently logged in.
- `gator addfeed <name> <url>`: adds a new feed, and follows it for current user.
- `gator feeds`: list all feeds.
- `gator follow <url>`: follow a stored feed for the current user.
- `gator following`: list all feeds the current user is following.
- `gator unfollow <url>`: unfollow a feed for the current user.
- `gator agg <time_between_reqs>`: fetch feeds at the given frequency and print them.
- `gator browse [limit]`: prints the latest posts from the current user followed feeds. Is limited to 2 by default.
- `gator reset`: resets gator's database to a blank state.
