#!/bin/bash

grpcurl -plaintext -d '{
  "authorID": "dummy-user",
  "timestamp": 1680000000,
  "title": "Test Video",
  "description": "This is a test video",
  "videoThumbnailRef": "thumbnail.jpg",
  "videoRef": "video.mp4",
  "videoVisibilityType": 1
}' localhost:3002 videoservice.VideoService/UploadVideo