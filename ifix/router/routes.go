//***************************//
// Package Name: Router
// Date Of Creation: 09/01/2021
// Authour Name: Moloy Mondal
// History: N/A
// Synopsis: Routes are defined here
// Functions: PostRequestHandler,main
// API: /addmstclient Inputs:  {"code": <string>,"name":<string>,"description":<string>,"ClientAuditFlg":<single character>}
// API: /getmstclientbyid Inputs:  {"id":<Number>}
// API: /delmstclientbyid Inputs:  {"id":<Number>}
// API: /updatemstclientbyid Inputs:  {"id":<Number>,code": <string>,"name":<string>,"description":<string>,"ClientAuditFlg":<single character>}
// API: /getmstclientall Inputs:  N/A
//
// API: /addmstcountry Inputs:  {"code": <string>,"name":<string>,"description":<string>,"ClientAuditFlg":<single character>}
// API: /getmstcountrybyid Inputs:  {"id":<Number>}
// API: /getmstcountryall Inputs:  {"id":<Number>}
// API: /delmstcountrybyid Inputs:  {"id":<Number>,code": <string>,"name":<string>,"description":<string>,"ClientAuditFlg":<single character>}
// API: /updatemstcountrybyid Inputs:  N/A
// Global Variable: N/A
// Version: 1.0.0
//***************************//

package router

import (
	"iFIX/ifix/handlers"
	"net/http"
)

// Route is a basic sturct
type Route struct {
	Name        string
	Method      string
	Pattern     string
	HandlerFunc http.HandlerFunc
}

type Routes []Route

var routes = Routes{
	Route{
		"createclientuser",
		"POST",
		"/createclientuser",
		handlers.AddClientUser,
	},
	Route{
		"deleteclientuser",
		"POST",
		"/deleteclientuser",
		handlers.DeleteClientUser,
	},
	Route{
		"updateclientuser",
		"POST",
		"/updateclientuser",
		handlers.UpdateClientUser,
	},
	Route{
		"getclientuser",
		"POST",
		"/getclientuser",
		handlers.GetAllClientUsers,
	}, Route{
		"login",
		"POST",
		"/login",
		handlers.Login,
	},
	Route{
		"getUserDetailsById",
		"POST",
		"/getUserDetailsById",
		handlers.GetUserDetailsById,
	},
}
