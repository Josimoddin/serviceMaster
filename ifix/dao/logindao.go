package dao

import (
	"database/sql"
	"iFIX/ifix/entities"
	"iFIX/ifix/logger"
	"log"
)

func (mdao DbConn) Login(tz *entities.LoginEntityReq) ([]entities.LoginEntityReq, error) {
	log.Println("In side dao")
	var logindetails = "SELECT a.id as ID,a.password as Password,a.clientid as Clientid,a.mstorgnhirarchyid as Mstorgnhirarchyid,a.useremail as UserEmail ,a.usermfa as UserMFA, coalesce(a.secretkey,'') SecretKey,b.mstorgnhierarchytypeid as OrgnTypeId,b.orgmfa as OrgMFA from mstclientuser a,mstorgnhierarchy b where a.mstorgnhirarchyid=b.id and a.loginname=? and a.mstorgnhirarchyid in (select id from mstorgnhierarchy where code=? ) and a.activeflag=1 and a.deleteflag=0"

	values := []entities.LoginEntityReq{}
	rows, err := mdao.DB.Query(logindetails, tz.Loginname, tz.Code)
	defer rows.Close()
	if err != nil {
		logger.Log.Print("Login Get Statement Prepare Error", err)
		log.Print("Login Get Statement Prepare Error", err)
		return values, err
	}
	for rows.Next() {
		value := entities.LoginEntityReq{}
		err = rows.Scan(&value.ID, &value.Password, &value.Clientid, &value.Mstorgnhirarchyid, &value.UserEmail, &value.UserMFA, &value.Secretkey, &value.OrgnTypeId, &value.OrgMFA)
		if err != nil {
			logger.Log.Print("Login Scan Error", err)
			log.Print("Login Scan Error", err)
			return values, err
		}
		values = append(values, value)
	}
	return values, nil
}

func (dbc DbConn) Deleteuserticketbyuserid(userid int64) error {
	logger.Log.Println("In side Deleteuserticket")
	var deleteticketuseruserid = "DELETE from mstuserrecord where userid=?  and deleteflg=0"

	stmt, err := dbc.DB.Prepare(deleteticketuseruserid)
	defer stmt.Close()
	if err != nil {
		logger.Log.Println("Deleteuserticketbyuserid Prepare Statement  Error", err)
		return err
	}
	_, err = stmt.Exec(userid)
	if err != nil {
		logger.Log.Println("Deleteuserticketbyuserid Execute Statement  Error", err)
		return err
	}
	//lastInsertedId, err := res.LastInsertId()
	return nil
}

func Deletetoken(tx *sql.Tx, id int64) error {
	log.Println("In side dao")
	var deletetoken = "DELETE from msttoken WHERE userid=? and deleteflg=0"

	stmt, err := tx.Prepare(deletetoken)

	if err != nil {
		logger.Log.Print("deletetoken Prepare Statement  Error: ", err)
		log.Print("deletetoken Prepare Statement  Error: ", err)
		return err
	}
	defer stmt.Close()
	_, err = stmt.Exec(id)
	if err != nil {
		logger.Log.Print("deletetoken Execute Statement  Error: ", err)
		log.Print("deletetoken Execute Statement  Error: ", err)
		return err
	}
	return nil
}
func Inserttoken(tx *sql.Tx, id int64, token string) error {
	log.Println("In side dao")
	var inserttoken = "INSERT into msttoken(token,userid) values(?,?)"

	stmt, err := tx.Prepare(inserttoken)

	if err != nil {
		logger.Log.Print("inserttoken Prepare Statement  Error", err)
		log.Print("inserttoken Prepare Statement  Error", err)
		return err
	}
	defer stmt.Close()
	_, err = stmt.Exec(token, id)
	if err != nil {
		logger.Log.Print("inserttoken Execute Statement  Error", err)
		log.Print("inserttoken Execute Statement  Error", err)
		return err
	}
	return nil
}
func (mdao DbConn) Gettoken(userid int64) (error, []string) {
	var tokens []string
	var gettoken = " SELECT token from msttoken where userid=? and deleteflg=0"

	stmt, err := mdao.DB.Prepare(gettoken)
	if err != nil {
		logger.Log.Print("Gettoken Statement Prepare Error", err)
		log.Print("Gettoken Statement Prepare Error", err)
		return err, tokens
	}
	defer stmt.Close()
	rows, err := stmt.Query(userid)
	if err != nil {
		logger.Log.Print("Gettoken Statement Execution Error", err)
		log.Print("Gettoken Statement Execution Error", err)
		return err, tokens
	}
	for rows.Next() {
		var token string
		rows.Scan(&token)
		tokens = append(tokens, token)
	}
	return nil, tokens
}
func (mdao DbConn) GetRolebyUserId(tz *entities.LoginEntityReq) ([]entities.LoginEntityResp, error) {
	log.Println("In side dao")
	var rolebyuser = "SELECT a.id as Roleid,a.issuperadmin isAdmin,a.rolename Rolename from mstclientuserrole a,mapclientuserroleuser b where b.roleid=a.id " +
		" and b.userid=? and b.activeflg=1 and b.deleteflg=0 and a.activeflg=1 and a.deleteflg=0"
	values := []entities.LoginEntityResp{}
	rows, err := mdao.DB.Query(rolebyuser, tz.ID)
	defer rows.Close()
	if err != nil {
		log.Print("GetRolebyUserId Get Statement Prepare Error", err)
		return values, err
	}
	for rows.Next() {
		value := entities.LoginEntityResp{}
		rows.Scan(&value.Roleid, &value.IsAdmin, &value.Rolename)
		value.Userid = tz.ID
		values = append(values, value)
	}
	return values, nil
}

func (mdao DbConn) Getorgdetailsbycode(tz *entities.LoginEntityReq) (error, []entities.LoginEntityResp) {
	values := []entities.LoginEntityResp{}
	var orgdetails = "SELECT id mstorgnhirarchyid,clientid,mstorgnhierarchytypeid orgnTypeId,logintypeid,islocallogin,name from mstorgnhierarchy where code=? and UNIX_TIMESTAMP() >= activationdate and activeflg=1 and deleteflg=0"

	stmt, err := mdao.DB.Prepare(orgdetails)
	if err != nil {
		logger.Log.Print("Getorgdetailsbycode Statement Prepare Error", err)
		log.Print("Getorgdetailsbycode Statement Prepare Error", err)
		return err, values
	}
	defer stmt.Close()
	rows, err := stmt.Query(tz.Code)
	if err != nil {
		logger.Log.Print("Getorgdetailsbycode Statement Execution Error", err)
		log.Print("Getorgdetailsbycode Statement Execution Error", err)
		return err, values
	}
	for rows.Next() {
		value := entities.LoginEntityResp{}
		rows.Scan(&value.Mstorgnhirarchyid, &value.Clientid, &value.OrgnTypeId, &value.Logintypeid, &value.Islocallogin, &value.Org)
		values = append(values, value)
	}
	return nil, values
}
func (mdao DbConn) GetUserDetailsById(tz *entities.UserEntity) ([]entities.UserEntity, error) {
	log.Println("In side dao")
	values := []entities.UserEntity{}
	var getuserdetails = "SELECT a.clientid as Clientid,a.mstorgnhirarchyid as Mstorgnhirarchyid,COALESCE(b.uploadedbgimage,'') uploadedbgimage,COALESCE(b.uploadedlogoimage,'') uploadedlogoimage,COALESCE(a.groupid,0) groupid,COALESCE(a.createtype,0) createtype,COALESCE(a.vipuser,'NA') vipuser,COALESCE(a.color,''),a.loginname as Loginname,a.name as Username,a.useremail as Email,a.usermobileno as Mobile,b.name as Mstorgnname,b.mstorgnhierarchytypeid as Orgntypeid,coalesce(b.logintypeid,0) logintypeid,c.name as Clientname,coalesce(a.branch,'NA') branch,coalesce(a.firstname,'NA') firstname,COALESCE(a.lastname,'NA') lastname from mstclientuser a,mstorgnhierarchy b,mstclient c where a.clientid=c.id and mstorgnhirarchyid=b.id  and a.id=? and a.activeflag=1 and a.deleteflag=0"

	rows, err := mdao.DB.Query(getuserdetails, tz.Userid)

	if err != nil {
		log.Print("GetUserDetailsbyId Get Statement Prepare Error", err)
		return values, err
	}
	defer rows.Close()
	for rows.Next() {
		value := entities.UserEntity{}
		err = rows.Scan(&value.Clientid, &value.Mstorgnhirarchyid, &value.Uploadedbgimage, &value.Uploadedlogoimage, &value.Deafultgroup, &value.Createtype, &value.Vipuser, &value.Color, &value.Loginname, &value.Username, &value.Email, &value.Mobile, &value.Mstorgnname, &value.Orgntypeid, &value.Logintypeid, &value.Clientname, &value.Branch, &value.Firstname, &value.Lastname)
		if err != nil {
			log.Print("GetUserDetailsbyId Scan Error", err)
			return values, err
		}
		value.Userid = tz.Userid
		values = append(values, value)
	}
	return values, nil
}
func (mdao DbConn) Getpropertybyroleid(tz *entities.UserEntity) ([]int64, error) {
	log.Println("In side dao")
	//log.Println("--------------PROPERTIES--------->",tz.Clientid,tz.Mstorgnhirarchyid,tz.Roleid)
	var ids []int64
	var propertyrole = "SELECT propertyid from mapuserroleproperty where clientid=? and mstorgnhirarchyid=? and roleid=? and activeflg=1 and deleteflg=0"

	rows, err := mdao.DB.Query(propertyrole, tz.Clientid, tz.Mstorgnhirarchyid, tz.Roleid)

	if err != nil {
		log.Print("Getpropertybyroleid Get Statement Prepare Error", err)
		logger.Log.Print("Getpropertybyroleid Get Statement Prepare Error", err)
		return ids, err
	}
	defer rows.Close()
	for rows.Next() {
		var value int64
		rows.Scan(&value)
		ids = append(ids, value)
	}
	return ids, nil
}
func (mdao DbConn) Getgroupbyuserid(tz *entities.LoginEntityReq) ([]entities.Usergroupentity, error) {
	log.Println("In side dao")
	values := []entities.Usergroupentity{}
	var groupbyuser = "SELECT distinct a.ismanagement,a.grpid,a.hascatalog,c.name as groupname,a.supportgrouplevelid as levelid from mstclientsupportgroup a,mstgroupmember b,mstsupportgrp c where b.userid=? and a.grpid=b.groupid and a.grpid = c.id and b.activeflg=1 and b.deleteflg=0 and a.activeflg=1 and a.deleteflg=0 and c.activeflg=1 and c.deleteflg=0"

	rows, err := mdao.DB.Query(groupbyuser, tz.ID)

	if err != nil {
		log.Print("Getgroupbyuserid Get Statement Prepare Error", err)
		logger.Log.Print("Getgroupbyuserid Get Statement Prepare Error", err)
		return values, err
	}
	defer rows.Close()
	for rows.Next() {
		value := entities.Usergroupentity{}
		rows.Scan(&value.IsManagement, &value.ID, &value.Hascatalog, &value.Groupname, &value.Levelid)
		values = append(values, value)
	}
	return values, nil
}
func (mdao DbConn) Getdefaultgroupbyid(tz *entities.UserEntity, id int64) ([]entities.UserEntity, error) {
	log.Println("In side dao", tz.Clientid, tz.Mstorgnhirarchyid, id)
	values := []entities.UserEntity{}
	var deafultgroupbyid = "SELECT coalesce(groupid,0) from mstdefaultsupportgrp WHERE clientid=? and mstorgnhirarchyid=? and userid=? and activeflg=1 and deleteflg=0"

	rows, err := mdao.DB.Query(deafultgroupbyid, tz.Clientid, tz.Mstorgnhirarchyid, id)

	if err != nil {
		log.Print("deafultgroupbyid Get Statement Prepare Error", err)
		logger.Log.Print("deafultgroupbyid Get Statement Prepare Error", err)
		return values, err
	}
	defer rows.Close()
	for rows.Next() {
		value := entities.UserEntity{}
		rows.Scan(&value.Deafultgroup)
		values = append(values, value)
	}
	return values, nil
}
func (mdao DbConn) Geturlbyuser(tz *entities.UserEntity) ([]entities.Userurlentity, error) {
	log.Println("\n\nIn side Geturlbyuser dao")
	log.Print(tz.Clientid, tz.Mstorgnhirarchyid)
	values := []entities.Userurlentity{}
	var geturls = "select a.name as urlkey,b.url from mstnonmenuurl b,msturlkey a where b.urlid=a.id and b.clientid=? and b.mstorgnhirarchyid=? and b.activeflg=1 and b.deleteflg=0"

	rows, err := mdao.DB.Query(geturls, tz.Clientid, tz.Mstorgnhirarchyid)

	if err != nil {
		log.Print("Geturlbyuser Get Statement Prepare Error", err)
		logger.Log.Print("Geturlbyuser Get Statement Prepare Error", err)
		return values, err
	}
	defer rows.Close()
	for rows.Next() {
		value := entities.Userurlentity{}
		rows.Scan(&value.Urlkey, &value.Url)
		values = append(values, value)
	}
	return values, nil
}
func (dbc DbConn) GetUserRolewiseActionname(page *entities.UserroleactionnameEntity) ([]int64, error) {
	logger.Log.Println("In side GelAllRecorddifferentiation")
	var getuserwiseroleaction = "select actionid from mstclientroleuseraction where clientid=? and mstorgnhirarchyid=? and roleid in (select roleid from mapclientuserroleuser where userid=? and activeflg=1 and deleteflg=0) and userid=? and activeflg=1 and deleteflg=0"

	logger.Log.Println(getuserwiseroleaction)
	var ids []int64
	rows, err := dbc.DB.Query(getuserwiseroleaction, page.Clientid, page.Mstorgnhirarchyid, page.UserID, page.UserID)
	defer rows.Close()
	if err != nil {
		logger.Log.Println("GetAllRecorddifferentiation Get Statement Prepare Error", err)
		return ids, err
	}
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			logger.Log.Println("Error in fetching data")
		}
		ids = append(ids, id)
	}
	return ids, nil
}
func (dbc DbConn) GetRolewiseActionname(page *entities.UserroleactionnameEntity) ([]int64, error) {
	logger.Log.Println("In side GelAllRecorddifferentiation")
	var getrolewiseaction = "select actionid from mstclientroleaction where clientid=? and mstorgnhirarchyid=? and roleid in (select roleid from mapclientuserroleuser where userid=? and activeflg=1 and deleteflg=0) and activeflg=1 and deleteflg=0"

	logger.Log.Println(getrolewiseaction)
	var ids []int64
	rows, err := dbc.DB.Query(getrolewiseaction, page.Clientid, page.Mstorgnhirarchyid, page.UserID)
	defer rows.Close()
	if err != nil {
		logger.Log.Println("GetAllRecorddifferentiation Get Statement Prepare Error", err)
		return ids, err
	}
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			logger.Log.Println("Error in fetching data")
		}
		ids = append(ids, id)
	}
	return ids, nil
}
