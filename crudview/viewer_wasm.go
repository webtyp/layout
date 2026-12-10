package crudview

import (
	photocapture "webtyp.com/components/photocapture/frontend"
	"webtyp.com/dom"
	"webtyp.com/media"
	mediafrontend "webtyp.com/media/frontend"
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
			devices, err := mediafrontend.Devices()
			if err != nil {
				found(false)
				return
			}
			for _, d := range devices {
				if d.Kind == mediafrontend.KindCamera {
					found(true)
					return
				}
			}
			found(false)
		}()
	}
}
