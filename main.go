package main

import (
    "bufio"
    "encoding/csv"
    "errors"
    "fmt"
    "os"
    "strconv"
    "strings"
)

type Question struct {
    Text    string
    Options []string
    Answer  int
}

type GameState struct {
    Name      string
    Points    int
    Questions []Question
}

func (g *GameState) Init() {
    fmt.Println("Seja bem-vindo ao quiz!")
    fmt.Print("Escreva o seu nome: ")

    reader := bufio.NewReader(os.Stdin)
    name, err := reader.ReadString('\n')
    if err != nil {
        panic("Erro ao ler a string")
    }

    g.Name = strings.TrimSpace(name)
    fmt.Printf("Vamos ao jogo, %s!\n\n", g.Name)
}

func (g *GameState) ProccessCSV() {
    f, err := os.Open("quizgo.csv")
    if err != nil {
        panic("Erro ao ler arquivo CSV")
    }
    defer f.Close()

    reader := csv.NewReader(f)
    reader.Comma = ';' 
    records, err := reader.ReadAll()
    if err != nil {
        panic("Erro ao ler CSV")
    }

    for index, record := range records {
        if index == 0 {
            continue // pula cabeçalho
        }

        if len(record) < 6 {
            fmt.Printf(" Linha %d ignorada: %v\n", index+1, record)
            continue
        }

        correctAnswer, _ := toInt(record[5])
        question := Question{
            Text:    record[0],
            Options: record[1:5],
            Answer:  correctAnswer,
        }

        g.Questions = append(g.Questions, question)
    }

    fmt.Printf(" %d perguntas carregadas.\n\n", len(g.Questions))
}

func (g *GameState) Run() {
    reader := bufio.NewReader(os.Stdin)

    for index, question := range g.Questions {
        fmt.Printf("\033[33m%d. %s\033[0m\n", index+1, question.Text)

        for j, option := range question.Options {
            fmt.Printf("[%d] %s\n", j+1, option)
        }

        fmt.Print("Digite uma alternativa: ")

        var answer int
        for {
            input, _ := reader.ReadString('\n')
            input = strings.TrimSpace(input)

            var err error
            answer, err = strconv.Atoi(input)
            if err != nil || answer < 1 || answer > len(question.Options) {
                fmt.Println("Entrada inválida. Digite o número da opção.")
                continue
            }
            break
        }

        if answer == question.Answer {
            fmt.Println("Parabéns, você acertou!\n")
            g.Points += 10
        } else {
            fmt.Printf("Errou! Resposta correta: %s\n\n", question.Options[question.Answer-1])
        }
    }
}

func main() {
    game := &GameState{Points: 0}
    game.ProccessCSV() 
    game.Init()
    game.Run()

    fmt.Printf("Fim de jogo, %s! Você fez %d pontos.\n", game.Name, game.Points)
}

func toInt(s string) (int, error) {
    i, err := strconv.Atoi(s)
    if err != nil {
        return 0, errors.New("não é permitido caractere diferente de número")
    }
    return i, nil
}