package main

import (
    "fmt"
    "time"
)

type Human struct {
    Name     string
    Age      int
    Location string
}

func (h *Human) SayHello() {
    fmt.Printf("Привет, меня зовут %s!\n", h.Name)
}

func (h *Human) GetBirthYear() int {
    currentYear := time.Now().Year()
    return currentYear - h.Age
}

type Action struct {
    Human
    Activity string
    Duration time.Duration
}

func (a *Action) PerformAction() {
    fmt.Printf("%s выполняет действие: %s в течение %v\n", a.Name, a.Activity, a.Duration)
}

func (a *Action) GetActivityInfo() {
    fmt.Printf("Активность: %s, Длительность: %v\n", a.Activity, a.Duration)
}

func main() {
    action := Action{
        Human: Human{
            Name:     "Иван",
            Age:      25,
            Location: "Москва",
        },
        Activity: "бег",
        Duration: 30 * time.Minute,
    }

    action.SayHello()
    fmt.Printf("Год рождения: %d\n", action.GetBirthYear())
    fmt.Printf("Местоположение: %s\n", action.Human.Location)

    action.PerformAction()
    action.GetActivityInfo()
}