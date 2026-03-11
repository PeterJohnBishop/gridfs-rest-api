package server

import (
	"gridfs-rest-api/server/storage"
	"io"
	"net/http"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo/gridfs"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

var limit int64 = 20 * 1024 * 1024 // 20 MB

func AddLargeFileRoutes(r *gin.Engine, storageClient *storage.Storage) {
	v1 := r.Group("/v1", MaxUploadSize(limit))
	v1.POST("/lgfile", func(c *gin.Context) {
		file, header, err := c.Request.FormFile("lgFile")
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "File required"})
			return
		}
		defer file.Close()

		uploadOpts := options.GridFSUpload().SetMetadata(bson.M{
			"contentType": header.Header.Get("Content-Type"),
		})

		// open an upload stream
		uploadStream, err := storageClient.Bucket.OpenUploadStream(
			c.Request.Context(),
			header.Filename,
			uploadOpts,
		)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to open stream"})
			return
		}
		defer uploadStream.Close()

		// write data to the stream
		_, err = io.Copy(uploadStream, file)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Upload failed during copy"})
			return
		}

		if err := uploadStream.Close(); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to finalize upload"})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"message": "Large file uploaded successfully",
			"file_id": uploadStream.FileID,
		})
	})

	v1.GET("/lgfile", func(c *gin.Context) {

		cursor, err := storageClient.Bucket.Find(c.Request.Context(), bson.D{})
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to query files"})
			return
		}
		defer cursor.Close(c.Request.Context())

		var files []gin.H
		for cursor.Next(c.Request.Context()) {
			var file gridfs.File
			if err := cursor.Decode(&file); err != nil {
				continue
			}

			// extract metadata using Lookup
			contentType := "unknown"
			if val, err := file.Metadata.LookupErr("contentType"); err == nil {
				if str, ok := val.StringValueOK(); ok {
					contentType = str
				}
			}

			files = append(files, gin.H{
				"id":           file.ID,
				"name":         file.Name,
				"size_bytes":   file.Length,
				"upload_date":  file.UploadDate,
				"content_type": contentType,
			})
		}

		c.JSON(http.StatusOK, files)
	})

	v1.GET("/lgfile/:id", func(c *gin.Context) {
		fileID, _ := primitive.ObjectIDFromHex(c.Param("id"))

		// open a download stream
		downloadStream, err := storageClient.Bucket.OpenDownloadStream(
			c.Request.Context(),
			fileID,
		)
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "File not found"})
			return
		}
		defer downloadStream.Close()

		// get file meta data
		fileInfo := downloadStream.GetFile()

		// default content type
		contentType := "application/octet-stream"

		// check if Metadata is not empty and contains the key
		if len(fileInfo.Metadata) > 0 {
			// Lookup returns a bson.RawValue
			if val, err := fileInfo.Metadata.LookupErr("contentType"); err == nil {
				// Convert the BSON value to a Go string
				if str, ok := val.StringValueOK(); ok {
					contentType = str
				}
			}
		}

		// set the header and stream
		c.Header("Content-Type", contentType)

		// Copy the stream directly to the Gin response writer
		_, err = io.Copy(c.Writer, downloadStream)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Streaming failed"})
		}
	})

	v1.DELETE("/lgfile/:id", func(c *gin.Context) {
		idHex := c.Param("id")
		fileID, err := bson.ObjectIDFromHex(idHex)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID"})
			return
		}

		// delete from GridFS
		err = storageClient.Bucket.Delete(c.Request.Context(), fileID)
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "File not found or already deleted"})
			return
		}

		c.JSON(http.StatusOK, gin.H{"message": "File deleted successfully"})
	})
}
