# Weather Dojo

The greatest weather injester this side of town.

## Things to do

[x] Load data from the weather service
[x] Save it to postgres
[ ] Display status from this api
[ ] Build a simple interface to display progress
[ ] Add map selection

## Installqtion

To run this app you will need `docker-compose` (for postgres)

```
$ docker-compose up -d
```

After which you can run the app

```
$ make && ./build/weatherdojo
```