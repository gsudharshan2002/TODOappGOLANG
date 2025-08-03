package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"time"


)
type Todo struct{
    Task string `jsob:"task"`
    Completed bool `json:"completed"`
    CreatedAt time.Time `json:"create_at"`
}
const file="todo.json"
func saveTODO(todos []Todo) error{
    data,err:=json.MarshalIndent(todos,"","  ")
    if err!=nil{
        return err
    }
    return os.WriteFile(file,data,0644)
}

func loadTODO()([]Todo,error){
    var todos []Todo
    data,err:=os.ReadFile(file)

    if err !=nil{
        if os.IsNotExist(err){
            return todos,nil
        }
        return nil,err
    }
    err=json.Unmarshal(data,&todos)
    return todos,err
}
func main(){
    add:=flag.String("add","","add a new TODo item ")
    list:=flag.Bool("list",false,"list of TODO")
    deleteIndex:=flag.Int("del",-1,"delete at index ")
    doneIndex:=flag.Int("done",-1,"mark done by index")

    flag.Parse()

    todos,err:=loadTODO()

    if err!=nil{
        fmt.Println("error in Todo:",err)
        return 
    }

    switch {
    case *add != "":
        newTodo:=Todo{
            Task:*add,
            Completed: false,
            CreatedAt: time.Now(),
        }
        todos=append(todos, newTodo)
        err:=saveTODO(todos)

        if err != nil{
            fmt.Println("Error in adding todo",err)
            return
        }
        fmt.Println("todo added ",newTodo)
    case *list:
        if len(todos)==0{
            fmt.Println("todo is empty")
            return
        }
        fmt.Println("Todo list:")
        for i,todo :=range todos{
            status := "❌"
			if todo.Completed {
				status = "✅"
			}
			fmt.Printf("%d. %s [%s] (%s)\n", i+1, todo.Task, status, todo.CreatedAt.Format("02 Jan 2006 15:04"))
        }
    case *deleteIndex > 0:
        if *deleteIndex>len(todos){
            fmt.Println("invalid index")
            return
        }
        removed:=todos[*deleteIndex-1]
        todos=append(todos[:*deleteIndex-1],todos[*deleteIndex:]...)
        err:=saveTODO(todos)
        if err !=nil{
            fmt.Println("error in saving ",err)
            return 
        }
        fmt.Printf("saved changes and task %s detelted at %d",removed.Task,*deleteIndex)

     case *doneIndex >0:
        if *doneIndex > len(todos) {
			fmt.Println("❌ Invalid TODO number.")
			return
		}
        todos[*doneIndex-1].Completed=true
        err:=saveTODO(todos)

        if err != nil{
            fmt.Println("error in save at mark as done ",err)
            return
        }
        fmt.Println("marked complete the task ",todos[*doneIndex-1].Task)

    default:
        fmt.Println("ℹ️ Usage:")
		fmt.Println("  -add \"Task name\"     ➜ Add new TODO")
		fmt.Println("  -list                ➜ List all TODOs")
		fmt.Println("  -delete <number>     ➜ Delete TODO by number")
		fmt.Println("  -done <number>       ➜ Mark TODO as done")

    }

}