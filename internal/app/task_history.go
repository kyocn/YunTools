package app

import (
	"fmt"
	"yuntools/internal/tasks"
)

func (a *App) requestRemoveTask(job tasks.Job) {
	if a.jobs == nil || (job.State != tasks.Done && job.State != tasks.Failed) {
		return
	}
	a.err, a.notice = "", ""
	a.confirm = &confirmation{
		Title:  "删除任务记录",
		Detail: fmt.Sprintf("删除「%s」这条记录？\n\n只删本机记录，不删云上的文件、证书，也不删已经下到本地的文件。失败的这条就不能从这里重试了。上传没传完的分片也不会自动清。", job.Title),
		Run: func() {
			if err := a.jobs.Remove(job.ID); err != nil {
				a.err = "删除任务记录失败：" + a.safeError(err)
				return
			}
			a.notice = "已删除任务记录"
		},
	}
}

func (a *App) requestClearFinishedTasks() {
	if a.jobs == nil {
		return
	}
	count := 0
	for _, job := range a.jobs.Snapshot() {
		if job.State == tasks.Done || job.State == tasks.Failed {
			count++
		}
	}
	a.err, a.notice = "", ""
	if count == 0 {
		a.notice = "暂无可清空的已结束任务"
		return
	}
	a.confirm = &confirmation{
		Title:  "清空已结束任务",
		Detail: fmt.Sprintf("有 %d 条已完成或失败的记录。清空后，进行中和已暂停的还留着。\n\n只清本机记录，不删云上的文件、证书，也不删已经下到本地的文件。失败的就不能从这里重试了。上传没传完的分片也不会自动清。", count),
		Run: func() {
			count, err := a.jobs.ClearFinished()
			if err != nil {
				a.err = "清空任务记录失败：" + a.safeError(err)
				return
			}
			a.notice = fmt.Sprintf("已清空 %d 条已结束任务记录", count)
		},
	}
}
