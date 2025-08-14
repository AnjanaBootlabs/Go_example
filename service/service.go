package service

import (
	"fmt"
	"gin-server/connectDB"
	"gin-server/model"
	"github.com/goccy/go-json"
	"github.com/google/uuid"
	"golang.org/x/net/context"
	"net/http"
	"strings"
)

//func GettingUser(ctx context.Context) (string, error) {
//	logger := logrus.WithContext(ctx)
//	user := ctx.Value("traceid").(string)
//	logger.Print("5555")
//	return user, nil
//}

//type WaitGroupCount struct {
//	sync.WaitGroup
//	count int64
//}
//
//func (wg *WaitGroupCount) Add(delta int) {
//	atomic.AddInt64(&wg.count, int64(delta))
//	wg.WaitGroup.Add(delta)
//}
//
//func (wg *WaitGroupCount) Done() {
//	atomic.AddInt64(&wg.count, -1)
//	wg.WaitGroup.Done()
//}
//
//func (wg *WaitGroupCount) GetCount() int {
//	return int(atomic.LoadInt64(&wg.count))
//}

//func FetchDta(ctx context.Context) (model.Record, error) {
//	resp, err := http.Get("https://dummyjson.com/users?limit=1000")
//	if err != nil {
//		errors.New("not found")
//	}
//	defer resp.Body.Close()
//	var users model.Record
//	err = json.NewDecoder(resp.Body).Decode(&users)
//	if err != nil {
//		errors.New("decode error")
//	}
//	batchSize := 100
//	var wg sync.WaitGroup
//	var counter atomic.Int32
//	fmt.Println(wg, "length")
//	for i := 0; i < len(users.Users); i += batchSize {
//		end := i + batchSize
//		if end > len(users.Users) {
//			end = len(users.Users)
//		}
//		batch := users.Users[i:end]
//		wg.Add(1)
//		counter.Add(1)
//		fmt.Println("Goroutine Added, Total Active:", counter.Load())
//		fmt.Println(wg, "length")
//		go func(batch []model.User) {
//			err := dao.InsertDta(ctx, batch)
//			if err != nil {
//				fmt.Println("insert error", err)
//			}
//			defer wg.Done()
//			defer counter.Add(-1)
//			fmt.Println("Goroutine Added, Total Active:", counter.Load())
//		}(batch)
//	}
//	wg.Wait()
//	fmt.Println("All done. Final active:", counter.Load())
//	return users, nil
//}

func Registration(ctx context.Context) ([]model.User, error) {
	resp, err := http.Get("https://dummyjson.com/users?limit=1000")
	if err != nil {
		return nil, fmt.Errorf("failed to fetch users: %w", err)
	}
	defer resp.Body.Close()
	var data struct {
		Users []model.User `json:"users"`
	}
	err = json.NewDecoder(resp.Body).Decode(&data)
	if err != nil {
		return nil, fmt.Errorf("decode error: %w", err)
	}
	return data.Users, nil
}

//
//func GetDetails(users []model.User) <-chan model.User {
//	out := make(chan model.User)
//	go func() {
//		for _, name := range users {
//			fmt.Println(name, "name")
//			out <- name
//		}
//		close(out)
//	}()
//	return out
//}
//
//func GenerateEmail(in <-chan model.User) <-chan model.User {
//	out := make(chan model.User)
//	go func() {
//		for user := range in {
//			user.Email = fmt.Sprintf("%s.%s@company.com", strings.ToLower(user.FirstName), strings.ToLower(user.LastName))
//			out <- user
//		}
//		close(out)
//	}()
//	return out
//}
//
//func GenerateID(in <-chan model.User) <-chan model.User {
//	out := make(chan model.User)
//	go func() {
//		for user := range in {
//			user.ID = uuid.New().String()
//			out <- user
//		}
//		close(out)
//	}()
//	return out
//}
//

func InsertData(ctx context.Context, in <-chan model.User) error {
	collect := connectDB.ConnectDB()
	var docs []interface{}

	for user := range in {
		docs = append(docs, user)
	}

	_, err := collect.InsertMany(ctx, docs)
	if err != nil {
		fmt.Println(err)
	}
	return nil
}

//
//func RunPipeline(ctx context.Context) ([]model.User, error) {
//	users, err := Registration(ctx)
//	if err != nil {
//		return nil, err
//	}
//	fmt.Println(" Registration", len(users))
//	detailschan := GetDetails(users)
//	emailchan := GenerateEmail(detailschan)
//	idchan := GenerateID(emailchan)
//	if err := InsertData(ctx, idchan); err != nil {
//		return nil, err
//	}
//	return users, nil
//}

func GetDetails(users []model.User, out chan<- model.User) {
	for _, name := range users {
		fmt.Println(name, "name")
		out <- name
	}
	close(out)
}

func GenerateEmail(in <-chan model.User, out chan<- model.User) {
	for user := range in {
		user.Email = fmt.Sprintf("%s.%s@company.com",
			strings.ToLower(user.FirstName),
			strings.ToLower(user.LastName))
		out <- user
	}
	close(out)
}

func GenerateID(in <-chan model.User, out chan<- model.User) {
	for user := range in {
		user.ID = uuid.New().String()
		out <- user
	}
	close(out)
}
func RunPipeline(ctx context.Context) ([]model.User, error) {
	users, err := Registration(ctx)
	if err != nil {
		return nil, err
	}
	fmt.Println("Registration", len(users))

	detailsChan := make(chan model.User)
	emailChan := make(chan model.User)
	idChan := make(chan model.User)

	go GetDetails(users, detailsChan)
	go GenerateEmail(detailsChan, emailChan)
	go GenerateID(emailChan, idChan)

	if err := InsertData(ctx, idChan); err != nil {
		return nil, err
	}
	return users, nil
}
