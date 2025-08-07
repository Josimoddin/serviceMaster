package models

import (
	"database/sql"
	"fmt"
	"iFIX/ifix/config"
	"iFIX/ifix/dao"
	"iFIX/ifix/entities"
	"iFIX/ifix/logger"
	"iFIX/ifix/utility"
	"log"
	"sync"
)

var lock = &sync.Mutex{}

func Createandinserttoken(values []entities.LoginEntityReq, tx *sql.Tx) (string, error) {
	tokenString, tokerr := utility.CreateToken(values[0].ID)
	if tokerr != nil {
		log.Print("token create error", tokerr)
		logger.Log.Print("token create error", tokerr)
		return "", tokerr
	}
	//logger.Log.Print(" is Locked :", utility.MutexLocked(lock))
	//log.Print(" is Locked :", utility.MutexLocked(lock))
	err := dao.Deletetoken(tx, values[0].ID)
	if err != nil {

		tx.Rollback()
		return "", err
	}
	err = dao.Inserttoken(tx, values[0].ID, tokenString)
	if err != nil {
		tx.Rollback()
		return "", err
	}
	return tokenString, nil
}

func fetchlogindetails(values []entities.LoginEntityReq, db *sql.DB, tokenString string) ([]entities.LoginEntityResp, bool, error, string) {
	val := entities.LoginEntityResp{}
	t := []entities.LoginEntityResp{}
	dataAccess := dao.DbConn{DB: db}

	if values[0].Clientid == 1 {
		val.Clientid = values[0].Clientid
		val.Mstorgnhirarchyid = values[0].Mstorgnhirarchyid
		val.OrgnTypeId = values[0].OrgnTypeId
		val.Userid = values[0].ID
		val.Token = tokenString
		t = append(t, val)
		return t, true, nil, ""
	} else {
		roles, err1 := dataAccess.GetRolebyUserId(&values[0])
		if err1 != nil {
			return t, false, err1, "Something Went Wrong"
		} else {
			if len(roles) == 0 {
				return t, false, nil, "User is not mapped with any role"
			} else {
				roles[0].Clientid = values[0].Clientid
				roles[0].Mstorgnhirarchyid = values[0].Mstorgnhirarchyid
				roles[0].OrgnTypeId = values[0].OrgnTypeId
				roles[0].Token = tokenString

				return roles, true, nil, ""

			}
		}
	}
}

func Loginchecking(tz *entities.LoginEntityReq) ([]entities.LoginEntityResp, bool, error, string) {
	log.Println("In side model Loginchecking")
	logger.Log.Println("In side model")
	// logger.Log.Print(" is Locked :", utility.MutexLocked(lock), "  ", tz.Loginname)
	// log.Print(" is Locked :", utility.MutexLocked(lock), "  ", tz.Loginname)
	//if utility.MutexLocked(lock) == false {
	lock.Lock()
	defer lock.Unlock()
	//}
	db, err := config.ConnectMySqlDbSingleton()
	//db, err := config.ConnectMySqlDb()

	if err != nil {
		log.Println("database connection failure", err)
		return nil, false, err, "Something Went Wrong"
	}
	//defer db.Close()
	dataAccess := dao.DbConn{DB: db}

	err1, values := dataAccess.Getorgdetailsbycode(tz)
	if err1 != nil {
		return nil, false, err1, "Something Went Wrong"
	}
	log.Println("values:", len(values), tz.Loginname)
	if len(values) > 0 {

		log.Println("Local Login")
		logger.Log.Println("Local Login")
		details, success, err, msg := Login(tz, db)
		if err != nil || !success {
			return nil, false, err, msg
		} else {
			details[0].Logintypeid = values[0].Logintypeid
			return details, true, nil, ""
		}
		//return nil, false, nil, "No login type mapped.."

	} else {
		return nil, false, nil, "Sorry...Invalid Credentials"
	}
}

func Login(tz *entities.LoginEntityReq, db *sql.DB) ([]entities.LoginEntityResp, bool, error, string) {
	log.Println("In side model")
	//lock.Lock()
	//defer lock.Unlock()
	//db, err := config.ConnectMySqlDbSingleton()
	//db, err := config.ConnectMySqlDb()
	//if err != nil {
	//	log.Println("database connection failure", err)
	//	return nil, false, err, "Something Went Wrong"
	//}
	//defer db.Close()
	dataAccess := dao.DbConn{DB: db}
	tx, err := db.Begin()
	if err != nil {
		logger.Log.Println("Transaction creation error.", err)
		return nil, false, err, "Something Went Wrong"
	}
	values, err1 := dataAccess.Login(tz)
	if err1 != nil {
		return nil, false, err1, "Something Went Wrong"
	}

	//logger.Log.Println("===========values==============", values)
	if len(values) > 0 {
		values[0].Loginname = tz.Loginname
		pwdMatch := utility.ComparePasswords(values[0].Password, []byte(tz.Password))
		if pwdMatch {
			//after passwordmatches we have to write the code for authienticator

			token, err := Createandinserttoken(values, tx)
			if err != nil {
				tx.Rollback()
				return nil, false, err, "Something Went Wrong"
			}
			err = tx.Commit()
			if err != nil {
				logger.Log.Print("Token  Statement Commit error", err)
				return nil, false, err, ""
			}

			details, success, err, msg := fetchlogindetails(values, db, token)
			if err != nil {
				return nil, false, err, "Something Went Wrong"
			} else {
				if success {
					return details, true, nil, ""
				} else {
					return nil, false, nil, msg
				}
			}
		} else {
			fmt.Println("Password not matched")
			return nil, false, nil, "Sorry......Invalid Credentials"
		}
	} else {
		return nil, false, nil, "Sorry...Invalid Credentials"
	}
}

func GetUserDetailsById(tz *entities.UserEntity) ([]entities.UserEntity, bool, error, string) {
	log.Println("In side model")
	t := []entities.UserEntity{}
	val := entities.LoginEntityReq{}
	lock.Lock()
	defer lock.Unlock()
	db, err := config.ConnectMySqlDbSingleton()
	if err != nil {
		log.Println("database connection failure", err)
		return nil, false, err, "Something Went Wrong"
	}
	//defer db.Close()

	dataAccess := dao.DbConn{DB: db}
	values, err1 := dataAccess.GetUserDetailsById(tz)
	if err1 != nil {
		return t, false, err1, "Something Went Wrong"
	}
	//log.Println("values:",len(values),tz.Userid)
	if len(values) > 0 {
		val.ID = tz.Userid
		roles, err1 := dataAccess.GetRolebyUserId(&val)
		if err1 != nil {
			return t, false, err1, "Something Went Wrong"
		} else {
			if len(roles) == 0 {
				return t, false, nil, "User is not mapped with any role"
			} else {
				values[0].Rolename = roles[0].Rolename
				values[0].Roleid = roles[0].Roleid
				values[0].IsAdmin = roles[0].IsAdmin
				properties, err3 := dataAccess.Getpropertybyroleid(&values[0])
				//log.Println("length---->",len(properties))
				if err3 != nil {
					return nil, false, err3, "Something Went Wrong"
				} else {
					values[0].Propertyids = properties
				}
				groups, err2 := dataAccess.Getgroupbyuserid(&val)
				if err2 != nil {
					return t, false, err2, "Something Went Wrong"
				}
				values[0].Group = groups
				if len(groups) > 0 {
					def, err3 := dataAccess.Getdefaultgroupbyid(&values[0], tz.Userid)
					if err3 != nil {
						return t, false, err3, "Something Went Wrong"
					}
					log.Print("---> ", len(def))
					if len(def) > 0 {
						values[0].Deafultgroup = def[0].Deafultgroup
					} else {
						values[0].Deafultgroup = 0
					}
				}
				urls, err2 := dataAccess.Geturlbyuser(&values[0])
				if err2 != nil {
					return t, false, err2, "Something Went Wrong"
				}
				values[0].Urls = urls
				acn := entities.UserroleactionnameEntity{}
				acn.Clientid = values[0].Clientid
				acn.Mstorgnhirarchyid = values[0].Mstorgnhirarchyid
				acn.UserID = tz.Userid
				actions, _, err2, _ := GetUserActionname(db, &acn)
				if err2 != nil {
					return t, false, err2, "Something Went Wrong"
				} else {
					if len(actions) > 0 {
						for i := 0; i < len(actions); i++ {
							if actions[i] == 1 {
								values[0].Add = true
							} else if actions[i] == 2 {
								values[0].Delete = true
							} else if actions[i] == 3 {
								values[0].View = true
							} else {
								values[0].Edit = true
							}
						}
						return values, true, nil, ""
					} else {
						return values, true, nil, ""
					}
				}

			}
		}
	} else {
		return t, false, nil, "User Details Not Found"
	}
}
func Logout(tz *entities.UserEntity) ([]entities.UserEntity, bool, error, string) {
	log.Println("In side model")
	lock.Lock()
	defer lock.Unlock()
	db, err := config.ConnectMySqlDbSingleton()
	if err != nil {
		log.Println("database connection failure", err)
		return nil, false, err, "Something Went Wrong"
	}
	//defer db.Close()

	dataAccess := dao.DbConn{DB: db}
	err1 := dataAccess.Deleteuserticketbyuserid(tz.Userid)
	if err1 != nil {
		return nil, false, err1, "Something Went Wrong"
	}
	return nil, true, nil, ""
}
func GetUserActionname(db *sql.DB, tz *entities.UserroleactionnameEntity) ([]int64, bool, error, string) {
	logger.Log.Println("In side model")

	var ids []int64
	//defer db.Close()

	dataAccess := dao.DbConn{DB: db}
	ids, err1 := dataAccess.GetUserRolewiseActionname(tz)
	if err1 != nil {
		return ids, false, err1, "Something Went Wrong"
	}
	if len(ids) > 0 {
		return ids, true, nil, ""
	} else {
		ids, err1 := dataAccess.GetRolewiseActionname(tz)
		if err1 != nil {
			return ids, false, err1, "Something Went Wrong"
		}
		return ids, true, nil, ""
	}
}
