package crudview

import (
	"webtyp.com/components/photocapture"
	"webtyp.com/dom"
	"webtyp.com/media"
)

// In the browser the viewer can show the live camera: the first one the browser finds, a webcam or a capture card
// (an endoscope's video grabber is a camera to the browser), see newCamera in viewer.go. The «Camera» tile is offered only
// when the browser lists a camera: listing devices asks no permission.
func init() {
	newCamera = func(size media.PhotoSize, photoTaken func(photo []byte), closeIt func()) dom.Component {
		return &photocapture.PhotoCapture{PhotoTaken: photoTaken, Close: closeIt, PhotoSize: size}
	}
	findCamera = func(found func(bool)) {
		go func() {
			devices, err := media.Devices()
			if err != nil {
				found(false)
				return
			}
			for _, d := range devices {
				if d.Kind == media.KindCamera {
					found(true)
					return
				}
			}
			found(false)
		}()
	}
}
