/* 

Адаптер помогает сделать не совместимое API совместимым и использовать его.

Используйте адаптер следует, если работаем с сервисами или модулями,
API которых не совместимо с форматом в приложении.

Например:
При интеграции с устаревшими системами
При работе с библиотеками, имеющими несовместимые интерфейсы
При необходимости изменить формат данных без изменения основного кода
При объединении систем с разными протоколами взаимодействия

Преимущества:
Изоляция изменений — изменения в одной системе не влияют на другую
Повторное использование — адаптер можно использовать многократно
Упрощение кода — основной код не содержит логики преобразования
Гибкость — легко добавлять новые адаптеры для разных систем

Недостатки:
Дополнительная сложность — увеличивается количество классов
Производительность — возможны небольшие накладные расходы
Отладка — сложнее отлаживать из-за дополнительных уровней абстракции

Реальные примеры использования:
Интеграция платежных систем — разные платежные шлюзы имеют разные API, адаптер позволяет работать с ними через единый интерфейс.
Работа с базами данных — разные СУБД имеют разные API, адаптер позволяет абстрагироваться от конкретных реализаций.
Микросервисная архитектура — разные микросервисы могут использовать разные форматы данных, адаптер помогает в их интеграции.  

*/

package main

import (
    "encoding/json"
    "fmt"
)

// Исходная структура данных от API
type APIResponse struct {
    Entries []struct {
        UserName     string `json:"user_name"`
        EmailAddress string `json:"email_address"`
        ID           string `json:"ID"`
    } `json:"entries"`
}

// Целевая структура данных, с которой удобно работать
type User struct {
    UserName string `json:"user_name"`
    Email    string `json:"email"`
    ID       string `json:"id"`
}

// Адаптер - преобразует данные из одного формата в другой
type Adapter struct {
    apiResponse APIResponse
}

// Метод для создания адаптера из сырых данных
func NewAdapter(rawData []byte) (*Adapter, error) {
    var response APIResponse
    if err := json.Unmarshal(rawData, &response); err != nil {
        return nil, err
    }
    return &Adapter{apiResponse: response}, nil
}

// Метод преобразования данных
func (a *Adapter) ToUsers() []User {
    users := make([]User, len(a.apiResponse.Entries))
    for i, entry := range a.apiResponse.Entries {
        users[i] = User{
            UserName: entry.UserName,
            Email:    entry.EmailAddress,
            ID:       entry.ID,
        }
    }
    return users
}

func main() {
    rawData := `
    {
        "entries": [
            {
                "user_name": "Александр",
                "email_address": "alex@mail.ru",
                "ID": "1"
            },
            {
                "user_name": "Михаил",
                "email_address": "misha@gmail.com",
                "ID": "2"
            }
        ]
    }
    `
    
    // Создаем адаптер
    adapter, err := NewAdapter([]byte(rawData))
    if err != nil {
        fmt.Println("Ошибка при создании адаптера:", err)
        return
    }
    
    // Получаем преобразованные данные
    users := adapter.ToUsers()
    
    // Выводим результат
    fmt.Println("Преобразованные данные:")
    for _, user := range users {
        fmt.Printf("Имя: %s, Email: %s, ID: %s\n", user.UserName, user.Email, user.ID)
    }
}
