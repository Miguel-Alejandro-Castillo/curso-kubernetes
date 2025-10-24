# Comandos para levantar la aplicación
```bash
Docker pull golang # Descarga la última imagen oficial de Docker para Golang
```
```bash
docker run --rm -it -v ${PWD}:/go -p 9090:9090 --name golang-test golang bash # Inicia un contenedor temporal de Golang, mapeando el puerto 9090 y montando el directorio actual en /go (asegúrate de ejecutar este comando desde el directorio src)
```
```bash
docker build -t k8s-hands-on -f ./Dockerfile.dev . # se utiliza para construir una imagen Docker a partir de un archivo Dockerfile
```
```bash
docker run -d -p 9091:9090 --name k8s-hands-on k8s-hands-on # Inicia un contenedor Docker basado en la imagen k8s-hands-o
```
```bash
docker rm -f k8s-hands-on # Eliminar un contenedor de manera forzada
```
```bash
docker rm -fv k8s-hands-on # Eliminar un contenedor de manera forzada y tambien elimina los volumentes asociados al contenedor
```
```bash
go run main.go # Ejecuta la aplicación Go dentro del contenedor
```