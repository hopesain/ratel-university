# Ratel (Honey Badger) University
An experimental environment for exploring how artificial intelligence can be applied in academia and research institutions.


## Prerequisites
1. Make sure go v1.26.5 or higher is installed on your machine.
2. Have Goose and SQLc installed on machine. 
3. 


## Migrations & Queries
- To create a new table, use this guideline and run it on the root dir of the project:
```
goose -dir db/migrations create create_users sql
```
- Modify the generated with the contents of your liking.
- It's important to NOTE that we operate on a very strong rule that migrations files are not modified. Therefore, create a new migration if tables and their contents are to be altered. 
- All migrations are automatically run on app startup, once you run the binary.



## Useful Links 
- https://oneuptime.com/blog/post/2026-02-02-sqlite-go/view 
- https://pressly.github.io/goose/blog/2024/goose-sqlc/
- https://www.sqlite.org/datatype3.html
- https://hemanth101.medium.com/database-migrations-in-go-a-beginners-guide-to-goose-and-postgresql-0663de57aa7d


