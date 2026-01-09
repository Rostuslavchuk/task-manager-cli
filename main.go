package main

import (
	"fmt"
	"log"
	"os"
	"reflect"
	"strconv"
	"time"

	"github.com/gocarina/gocsv"

	"github.com/mergestat/timediff"
	"github.com/olekukonko/tablewriter"
	"github.com/olekukonko/tablewriter/renderer"
	"github.com/olekukonko/tablewriter/tw"
)

type File struct {
	Path string
	Full bool
	Data string
	Cmd  string
}
type CSV struct {
	ID      int       `csv:"id"`
	Task    string    `csv:"task"`
	Created time.Time `csv:"created"`
	Done    string    `csv:"done"`
}

func DrawTable(data [][]string, headers []string) {
	fmt.Println()

	mdRenderer := renderer.NewMarkdown()
	table := tablewriter.NewTable(os.Stdout, tablewriter.WithRenderer(mdRenderer))
	table.Header(headers)
	table.Bulk(data)
	table.Configure(func(config *tablewriter.Config) {
		config.Header.Alignment.Global = tw.AlignLeft
	})
	table.Render()

	fmt.Println()
}

func getHeaders(model interface{}, status bool) []string {
	t := reflect.TypeOf(model)
	var headers []string

	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)
		if !status && field.Name == "Done" {
			continue
		}
		header := field.Name
		if header == "" {
			header = field.Name
		}
		headers = append(headers, header)
	}

	return headers
}

func (f *File) getTasks() []*CSV {
	file, err := os.OpenFile(f.Path, os.O_RDWR|os.O_CREATE|os.O_APPEND, 0o644)
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	var tasks []*CSV
	if stat, _ := file.Stat(); stat.Size() > 0 {
		if err := gocsv.UnmarshalFile(file, &tasks); err != nil {
			log.Fatal(err)
		}
	}
	return tasks
}

func (f *File) saveTask(tasks []*CSV) {
	file, err := os.OpenFile(f.Path, os.O_RDWR|os.O_CREATE|os.O_TRUNC, 0o644)
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()
	gocsv.MarshalFile(&tasks, file)
}

func (f *File) Read() {
	tasks := f.getTasks()
	var newTasks [][]string

	for _, task := range tasks {
		timeDiff := timediff.TimeDiff(task.Created)
		if !f.Full && task.Done == "FALSE" {
			newTasks = append(newTasks, []string{
				strconv.Itoa(task.ID),
				task.Task,
				timeDiff,
			})
		}
		if f.Full {
			newTasks = append(newTasks, []string{
				strconv.Itoa(task.ID),
				task.Task,
				timeDiff,
				task.Done,
			})
		}
	}
	headers := getHeaders(CSV{}, f.Full)
	DrawTable(newTasks, headers)
}

func (f *File) Update() {
	tasks := f.getTasks()
	newTasks := []*CSV{}
	found := false

	for _, task := range tasks {
		target := strconv.Itoa(task.ID)
		if target == f.Data {
			found = true
			if f.Cmd == "remove" {
				continue
			}
			if f.Cmd == "complete" {
				task.Done = "TRUE"
			}
		}
		newTasks = append(newTasks, task)
	}

	if found {
		f.saveTask(newTasks)
		f.Read()
	}
}

func (f *File) Add() {
	tasks := f.getTasks()

	lastID := 0
	if len(tasks) > 0 {
		lastID = tasks[len(tasks)-1].ID
	}

	newTask := &CSV{
		ID:      lastID + 1,
		Task:    f.Data,
		Created: time.Now(),
		Done:    "FALSE",
	}
	tasks = append(tasks, newTask)
	f.saveTask(tasks)
	f.Read()
}

func CheckCommand(cmd string, data string) {
	fileData := &File{
		Path: "./file.csv",
	}
	switch cmd {
	case "add":
		fileData.Data = data
		fileData.Add()
	case "list":
		fileData.Full = (data == "--all")
		fileData.Read()
	case "remove", "complete":
		fileData.Data = data
		fileData.Cmd = cmd
		fileData.Update()
	default:
		data := [][]string{
			{"add {Action to do}", "Add new action"},
			{"remove {ID}", "Delete by ID"},
			{"list", "See active"},
			{"list {--all}", "See all"},
			{"complete {ID}", "Mark as completed"},
		}
		headers := []string{"Command", "Description"}
		DrawTable(data, headers)
	}
}

func main() {
	args := os.Args
	cmd, data := "", ""
	if len(args) > 1 {
		cmd = args[1]
	}
	if len(args) > 2 {
		data = args[2]
	}
	CheckCommand(cmd, data)
}
