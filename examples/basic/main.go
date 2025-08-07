package main

import (
	"fmt"
	"log"
	"time"

	"github.com/GopeedLab/gopeed/pkg/base"
	"github.com/GopeedLab/gopeed/pkg/download"
)

func main() {
	// 创建下载器配置
	cfg := &download.DownloaderConfig{
		StorageDir:      "./downloads",
		RefreshInterval: 1000, // 1秒刷新一次进度
		ProductionMode:  true,
	}

	// 创建下载器
	d := download.NewDownloader(cfg)
	if err := d.Setup(); err != nil {
		log.Fatal("设置下载器失败:", err)
	}
	defer d.Close()

	// 设置事件监听
	d.Listener(func(event *download.Event) {
		switch event.Key {
		case download.EventKeyStart:
			fmt.Printf("任务 %s 开始下载\n", event.Task.ID)
		case download.EventKeyDone:
			fmt.Printf("任务 %s 下载完成\n", event.Task.ID)
		case download.EventKeyError:
			fmt.Printf("任务 %s 下载出错: %v\n", event.Task.ID, event.Err)
		case download.EventKeyProgress:
			progress := event.Task.Progress
			if progress != nil && event.Task.Meta.Res != nil {
				// 计算进度百分比
				fmt.Printf("event %#v\n", event)
				total := event.Task.Meta.Res.Size
				percent := int64(0)
				if total > 0 {
					percent = progress.Downloaded * 100 / total
				}
				fmt.Printf("任务 %s 进度: %d%% (%.2f MB/s)\n 路径 d",
					event.Task.ID,
					percent,
					float64(progress.Speed)/1024/1024,
					cfg.DownloadDir)
			}
		}
	})

	// 创建下载请求
	req := &base.Request{
		// URL: "https://dl-z01a-0054.mypikpak.com/download/?fid=pYNHfUtYZqgI1JQ1JTlKHE1HcB8MyA48tdI5UKCPUZVCQasXRFZIq9ViUV15DUWlzzuTTxxBg54esD3bXGO4nmDoZzT-vUu_tJ2oJhKlEDU=&from=5&verno=3&prod=pikpak&expire=1754385833&g=D934934241BEB26637CF39542011705132848262&ui=YOxbcLHc_CCdkYYW&t=1&ms=39252240&th=39252240&f=1613176112&alt=0&us=0&hspu=&po=0&fileid=VOVm7OL_71ll1eJmqfM-yL6Lo2&userid=YOxbcLHc_CCdkYYW&pr=XQPkPvr9WWiIuMvELmrVevE-as1z4aLhUx_f7JwFHlptz3IpJas5ZXe4t4EBRr0kebeuW801E1EWMBysAOGpEtvnKckKDzcQGxbtLFk2Kq3GaDJ3rG6g-xwBS8ZjX_uP_7wZZBwdsVDcmb_3YsJXPd7xlXc7ygvdJwwIUp3u7l4dPvjziwAjdT85yghnad2r6vBUHhRFyWpXTXTAfuGkqVb-1Wv4oTXL7WPWPc_igYOpT4tKZJwxOoyKtXuBlrwefkkd_ZewShM3wPFB_O3BYDXq7urE0m1LwI2Zmd4tfZwSWVjR54LgzAHiYZ8bQedlzU40PPcoDaJPdYWnh8oJgQbJX3YR4ZXaVXsaxrScyXZGXMziVvjhwj4mUyw3RXzQalyEGrZYLNI1jyD9QGSHdvcxufa0Wd_noHZG4YkKN7E=&sign=D48334342C915F6F2B949937D058D83D", // 测试文件
		URL: "https://downloads.cursor.com/production/5d56108ff2401c28f239aa2a527ef424ce7719a3/darwin/universal/Cursor-darwin-universal.dmg",
	}

	// 创建下载任务
	taskId, err := d.CreateDirect(req, nil)
	if err != nil {
		log.Fatal("创建任务失败:", err)
	}

	fmt.Printf("创建任务成功，ID: %s\n", taskId)

	// 等待下载完成
	for {
		task := d.GetTask(taskId)
		if task == nil {
			fmt.Println("任务不存在")
			break
		}

		if task.Status == base.DownloadStatusDone {
			fmt.Println("下载完成!")
			break
		} else if task.Status == base.DownloadStatusError {
			fmt.Println("下载失败!")
			break
		}

		time.Sleep(time.Second)
	}

	// 获取所有任务
	tasks := d.GetTasks()
	fmt.Printf("总共有 %d 个任务\n", len(tasks))
}
