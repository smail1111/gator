# Gator


This is my seventh Boot.Dev project.

I will be building a muli-user CLI RSS feed aggregator that in Go which
adds RSS feeds from across the internet to be collected,
stores the posts in an SQL database,
and shows summaries of the aggregated posts within in the terminal,
along with a link to the full post.


# Requirements


1. Go

Install by running `curl -sS https://webi.sh/golang | sh` in your terminal on Linux/WSL/macOS.

Or follow the [official Golang installation instructions](https://go.dev/doc/install)


2. Postgres

Install on macOS with

`brew install postgresql@15`


Install on Linux/WSL with

`sudo apt update`

`sudo apt install postgresql postgresql-contrib`

Or follow the [official Microsoft installation instructions](https://learn.microsoft.com/en-us/windows/wsl/tutorials/wsl-database#install-postgresql)

_On Linux/WSL_ Set Password

`sudo passwd postgres`


# How To Use


1. Clone Repository


With GitHub CLI

`gh repo clone smail1111/gator`


2. Install Gator

While in the repository, run

`go build`

`go install`

This will install gator and allow you to use gator from any location.


3. Set Config

In your home directory, create a file named `.gatorconfig.json` with the following contents.


```
{
        "current_user_name": "",
        "connection_string": "postgres://postgres:postgres@localhost:5432/gator?sslmode=disable"
}
```


4. Use Gator


Get started by registering a user.


`gator register <name>`


# Commands


1. Register

`gator register <name>`

Register a new user in the database and login as that user.


2. Login

`gator login <name>`

Change the current user to another user in the database.


3. Reset

`gator reset`

Reset the database.


4. Users

`gator users`

Show a list of every user in the database, as well as the current user.


5. Addfeed

`gator addfeed <name> <url>`

Register an RSS feed in the database with a given name and URL.
Start following the feed.


6. Feeds

`gator feeds`

Shows a list of every registered feed's name, URL, and user.


7. Follow

`gator follow <url>`

Follow a feed by URL that another user has already created.


8. Unfollow

`gator unfollow <url>`

Stop following a feed by URL.


9. Following

`gator following`

View every feed you are following.


10. Agg

`gator agg <interval>`

Continuously aggregate posts from every registered feed at a given interval such as `1h`.
Runs continuously, searching for new posts until the program is manually stopped.

11. Browse

`gator browse <limit>`

Show a summary of up to limit aggregated posts from feeds you are currently following.