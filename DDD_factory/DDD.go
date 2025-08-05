package main

import (
	"errors"
	"fmt"
	"strings"
)

// ========== 领域层 ==========
// 值对象 - 用户ID
type UserID struct {
	value string
}

func NewUserID(id string) (*UserID, error) {
	if id == "" {
		return nil, errors.New("user ID cannot be empty")
	}
	return &UserID{value: id}, nil
}

func (id *UserID) Value() string {
	return id.value
}

// 值对象 - 用户名
type Username struct {
	value string
}

func NewUsername(name string) (*Username, error) {
	name = strings.TrimSpace(name)
	if len(name) < 3 {
		return nil, errors.New("username must be at least 3 characters")
	}
	return &Username{value: name}, nil
}

func (u *Username) Value() string {
	return u.value
}

// 值对象 - 加密密码
type EncryptedPassword struct {
	value string
}

func NewEncryptedPassword(pwd string) *EncryptedPassword {
	return &EncryptedPassword{value: pwd}
}

func (p *EncryptedPassword) Value() string {
	return p.value
}

// 实体 - 用户
type User struct {
	id       *UserID
	username *Username
	password *EncryptedPassword
	status   string
	roles    []string
}

func (u *User) ID() string {
	return u.id.Value()
}

func (u *User) Username() string {
	return u.username.Value()
}

func (u *User) Activate() {
	u.status = "active"
}

func (u *User) IsActive() bool {
	return u.status == "active"
}

// 工厂接口
type UserFactory interface {
	CreateUser(username, rawPassword string) (*User, error)
}

// 工厂实现
type UserFactoryImpl struct {
	passwordEncoder PasswordEncoder
}

func NewUserFactory(encoder PasswordEncoder) *UserFactoryImpl {
	return &UserFactoryImpl{passwordEncoder: encoder}
}

func (f *UserFactoryImpl) CreateUser(username, rawPassword string) (*User, error) {
	// 创建值对象
	uname, err := NewUsername(username)
	if err != nil {
		return nil, fmt.Errorf("invalid username: %w", err)
	}

	// 密码加密
	encryptedPwd := f.passwordEncoder.Encode(rawPassword)

	// 创建用户实体
	return &User{
		id:       &UserID{value: GenerateUUID()}, // 实际项目使用真实UUID生成
		username: uname,
		password: NewEncryptedPassword(encryptedPwd),
		status:   "inactive",
		roles:    []string{"user"}, // 默认角色
	}, nil
}

// 领域服务
type UserRegistrationService struct {
	userRepo    UserRepository
	userFactory UserFactory
}

func NewUserRegistrationService(repo UserRepository, factory UserFactory) *UserRegistrationService {
	return &UserRegistrationService{
		userRepo:    repo,
		userFactory: factory,
	}
}

func (s *UserRegistrationService) RegisterUser(username, password string) (*User, error) {
	// 检查用户名唯一性（领域规则）
	if exists, _ := s.userRepo.UsernameExists(username); exists {
		return nil, errors.New("username already exists")
	}

	// 通过工厂创建用户
	user, err := s.userFactory.CreateUser(username, password)
	if err != nil {
		return nil, fmt.Errorf("user creation failed: %w", err)
	}

	// 保存用户
	if err := s.userRepo.Save(user); err != nil {
		return nil, fmt.Errorf("failed to save user: %w", err)
	}

	return user, nil
}

// ========== 基础设施层 ==========
// 密码编码器接口
type PasswordEncoder interface {
	Encode(rawPassword string) string
}

// Bcrypt密码编码器实现
type BCryptEncoder struct {
	cost int
}

func NewBCryptEncoder(cost int) *BCryptEncoder {
	return &BCryptEncoder{cost: cost}
}

func (e *BCryptEncoder) Encode(rawPassword string) string {
	// 实际项目使用 bcrypt.GenerateFromPassword
	return fmt.Sprintf("bcrypt$%d$%s", e.cost, rawPassword) // 模拟
}

// 用户仓库接口
type UserRepository interface {
	Save(user *User) error
	FindByID(id string) (*User, error)
	UsernameExists(username string) (bool, error)
}

// 模拟内存仓库实现
type InMemoryUserRepo struct {
	users map[string]*User
}

func NewInMemoryUserRepo() *InMemoryUserRepo {
	return &InMemoryUserRepo{
		users: make(map[string]*User),
	}
}

func (r *InMemoryUserRepo) Save(user *User) error {
	r.users[user.ID()] = user
	return nil
}

func (r *InMemoryUserRepo) FindByID(id string) (*User, error) {
	user, exists := r.users[id]
	if !exists {
		return nil, errors.New("user not found")
	}
	return user, nil
}

func (r *InMemoryUserRepo) UsernameExists(username string) (bool, error) {
	for _, user := range r.users {
		if user.Username() == username {
			return true, nil
		}
	}
	return false, nil
}

// ========== 应用层 ==========
// DTO对象
type RegisterUserRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type RegisterUserResponse struct {
	UserID   string `json:"user_id"`
	Username string `json:"username"`
	Status   string `json:"status"`
}

// 应用服务
type UserApplicationService struct {
	registrationService *UserRegistrationService
}

func NewUserApplicationService(regService *UserRegistrationService) *UserApplicationService {
	return &UserApplicationService{
		registrationService: regService,
	}
}

func (s *UserApplicationService) RegisterUser(req *RegisterUserRequest) (*RegisterUserResponse, error) {
	// 调用领域服务
	user, err := s.registrationService.RegisterUser(req.Username, req.Password)
	if err != nil {
		return nil, err
	}

	// 转换为DTO响应
	return &RegisterUserResponse{
		UserID:   user.ID(),
		Username: user.Username(),
		Status:   user.status,
	}, nil
}

// ========== 辅助函数 ==========
func GenerateUUID() string {
	// 实际项目使用 github.com/google/uuid
	return "generated-uuid"
}

// ========== 主函数 ==========
func main() {
	// 初始化基础设施
	encoder := NewBCryptEncoder(10)
	repo := NewInMemoryUserRepo()

	// 初始化领域层
	userFactory := NewUserFactory(encoder)
	regService := NewUserRegistrationService(repo, userFactory)

	// 初始化应用层
	appService := NewUserApplicationService(regService)

	// 模拟用户注册请求
	request := &RegisterUserRequest{
		Username: "john_doe",
		Password: "securePassword123",
	}

	// 执行注册
	response, err := appService.RegisterUser(request)
	if err != nil {
		fmt.Println("Registration failed:", err)
		return
	}

	fmt.Printf("User registered successfully!\nID: %s\nUsername: %s\nStatus: %s\n",
		response.UserID,
		response.Username,
		response.Status)

	// 尝试重复注册
	fmt.Println("\nAttempting duplicate registration...")
	_, err = appService.RegisterUser(request)
	fmt.Println("Result:", err)
}
