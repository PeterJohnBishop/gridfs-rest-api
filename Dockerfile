FROM golang:1.25.5-alpine
WORKDIR /app
COPY . .
ENV PORT=8080
ENV MONGODB_URI=mongodb+srv://Pierre81385:Bi$hop81385@cluster0.gr3nf.mongodb.net/?appName=Cluster0
ENV BUCKET_DB=lgfile_bucket
RUN go build -o go-app .
EXPOSE 8080
CMD ["./go-app"]
