package service

import (
	"context"
	"errors"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/plugins/imagepicker"
)

// ImagePicker abstracts native OS file/photo picking across desktop and mobile targets.
type ImagePicker interface {
	PickImage(ctx context.Context, title string) (string, error)
}

// MyGoImagePicker tries iOS/Android native photo picker first and falls back to desktop open dialog.
type MyGoImagePicker struct{}

func (MyGoImagePicker) PickImage(ctx context.Context, title string) (string, error) {
	paths, err := imagepicker.Pick(ctx, imagepicker.Options{
		Kind:  imagepicker.Images,
		Limit: 1,
	})
	if err == nil {
		if len(paths) == 0 {
			return "", nil
		}
		return paths[0], nil
	}
	if !errors.Is(err, errors.ErrUnsupported) {
		return "", err
	}

	picked, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
		Parent: mygo.CallerWindow(ctx),
		Title:  title,
		Filters: []mygo.FileFilter{
			{
				Name:       "图片文件",
				Extensions: []string{"png", "jpg", "jpeg", "webp", "gif"},
				MIMETypes:  []string{"image/*"},
			},
		},
	})
	if err != nil || len(picked) == 0 {
		return "", err
	}
	return picked[0], nil
}
