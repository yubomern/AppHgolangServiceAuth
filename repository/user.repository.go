package repository  

improt (


	"gorm.io/gorm"
	"golangmicroservices/domain"

	)

	type UserRepository interface {
		Save (user *domain.User)
		ExsitsByUsername(username  string) bool

	}




type userRepository struct {
	db *gorm.DB
}


func (repository * userRepository) Save(user *domain.User){
	repository.db.Save(user)
} 


func (repository *userRepository) ExsitsByUsername(username string) bool {
  var  count  int64 
  repository.db.Model(&domain.User{}) .Where ("username = ?" ,username ).Count (&count)
  return count > 0
}



