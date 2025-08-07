package pikpeed

// #cgo LDFLAGS: -static-libstdc++
/*
#include <stdlib.h>
*/
import "C"

import (
	"encoding/json"

	"github.com/GopeedLab/gopeed/pkg/base"
	"github.com/GopeedLab/gopeed/pkg/download"
	"github.com/GopeedLab/gopeed/pkg/rest"
	"github.com/GopeedLab/gopeed/pkg/rest/model"
)


//export Start
func Start(config string) (int, error) {
	var cfg model.StartConfig
	if err := json.Unmarshal([]byte(config), &cfg); err != nil {
		return 0, err
	}
	return rest.Start(&cfg)
}

//export Stop
func Stop() {
	rest.Stop()
}

//export CreateTask
func CreateTask(req string, opt string) (string, error) {
	var request base.Request
	if err := json.Unmarshal([]byte(req), &request); err != nil {
		return "", err
	}
	var options *base.Options
	if err := json.Unmarshal([]byte(opt), &options); err != nil {
		return "", err
	}

	// 先解析任务
	rr, err := rest.Downloader.Resolve(&request)
	if err != nil {
		return "", err
	}

	// 创建任务
	taskId, err := rest.Downloader.Create(rr.ID, options)
	if err != nil {
		return "", err
	}

	return taskId, nil
}

//export PauseTask
func PauseTask(taskId string) error {
	filter := &download.TaskFilter{
		IDs: []string{taskId},
	}
	return rest.Downloader.Pause(filter)
}

//export ContinueTask
func ContinueTask(taskId string) error {
	filter := &download.TaskFilter{
		IDs: []string{taskId},
	}
	return rest.Downloader.Continue(filter)
}

//export DeleteTask
func DeleteTask(taskId string, force bool) error {
	filter := &download.TaskFilter{
		IDs: []string{taskId},
	}
	return rest.Downloader.Delete(filter, force)
}

//export GetTask
func GetTask(taskId string) (string, error) {
	task := rest.Downloader.GetTask(taskId)
	if task == nil {
		return "", download.ErrTaskNotFound
	}

	data, err := json.Marshal(task)
	if err != nil {
		return "", err
	}

	return string(data), nil
}

//export GetTasks
func GetTasks() (string, error) {
	tasks := rest.Downloader.GetTasks()

	data, err := json.Marshal(tasks)
	if err != nil {
		return "", err
	}

	return string(data), nil
}
