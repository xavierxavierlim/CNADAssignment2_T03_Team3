# Use an official Go image as the base image
FROM golang:1.23.2

# Set the working directory in the container
WORKDIR /app

# Copy the Go module files and download dependencies
COPY go.mod go.sum ./
RUN go mod download

# Copy the application source code
COPY . .

# Build the Go application
RUN go build -o main .

# Command to run the executable
CMD ["./main"]
 
