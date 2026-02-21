package routers

import (
	beego "github.com/beego/beego/v2/server/web"
	"github.com/beego/beego/v2/server/web/context/param"
)

func init() {

    beego.GlobalControllerRouter["accounts_api/controllers:AccountVerificationController"] = append(beego.GlobalControllerRouter["accounts_api/controllers:AccountVerificationController"],
        beego.ControllerComments{
            Method: "Post",
            Router: `/`,
            AllowHTTPMethods: []string{"post"},
            MethodParams: param.Make(),
            Filters: nil,
            Params: nil})

    beego.GlobalControllerRouter["accounts_api/controllers:AccountVerificationController"] = append(beego.GlobalControllerRouter["accounts_api/controllers:AccountVerificationController"],
        beego.ControllerComments{
            Method: "GetAll",
            Router: `/`,
            AllowHTTPMethods: []string{"get"},
            MethodParams: param.Make(),
            Filters: nil,
            Params: nil})

    beego.GlobalControllerRouter["accounts_api/controllers:AccountVerificationController"] = append(beego.GlobalControllerRouter["accounts_api/controllers:AccountVerificationController"],
        beego.ControllerComments{
            Method: "GetOne",
            Router: `/:id`,
            AllowHTTPMethods: []string{"get"},
            MethodParams: param.Make(),
            Filters: nil,
            Params: nil})

    beego.GlobalControllerRouter["accounts_api/controllers:AccountVerificationController"] = append(beego.GlobalControllerRouter["accounts_api/controllers:AccountVerificationController"],
        beego.ControllerComments{
            Method: "Put",
            Router: `/:id`,
            AllowHTTPMethods: []string{"put"},
            MethodParams: param.Make(),
            Filters: nil,
            Params: nil})

    beego.GlobalControllerRouter["accounts_api/controllers:AccountVerificationController"] = append(beego.GlobalControllerRouter["accounts_api/controllers:AccountVerificationController"],
        beego.ControllerComments{
            Method: "Delete",
            Router: `/:id`,
            AllowHTTPMethods: []string{"delete"},
            MethodParams: param.Make(),
            Filters: nil,
            Params: nil})

    beego.GlobalControllerRouter["accounts_api/controllers:AccountsController"] = append(beego.GlobalControllerRouter["accounts_api/controllers:AccountsController"],
        beego.ControllerComments{
            Method: "Post",
            Router: `/`,
            AllowHTTPMethods: []string{"post"},
            MethodParams: param.Make(),
            Filters: nil,
            Params: nil})

    beego.GlobalControllerRouter["accounts_api/controllers:AccountsController"] = append(beego.GlobalControllerRouter["accounts_api/controllers:AccountsController"],
        beego.ControllerComments{
            Method: "GetAll",
            Router: `/`,
            AllowHTTPMethods: []string{"get"},
            MethodParams: param.Make(),
            Filters: nil,
            Params: nil})

    beego.GlobalControllerRouter["accounts_api/controllers:AccountsController"] = append(beego.GlobalControllerRouter["accounts_api/controllers:AccountsController"],
        beego.ControllerComments{
            Method: "GetOne",
            Router: `/:id`,
            AllowHTTPMethods: []string{"get"},
            MethodParams: param.Make(),
            Filters: nil,
            Params: nil})

    beego.GlobalControllerRouter["accounts_api/controllers:AccountsController"] = append(beego.GlobalControllerRouter["accounts_api/controllers:AccountsController"],
        beego.ControllerComments{
            Method: "Put",
            Router: `/:id`,
            AllowHTTPMethods: []string{"put"},
            MethodParams: param.Make(),
            Filters: nil,
            Params: nil})

    beego.GlobalControllerRouter["accounts_api/controllers:AccountsController"] = append(beego.GlobalControllerRouter["accounts_api/controllers:AccountsController"],
        beego.ControllerComments{
            Method: "Delete",
            Router: `/:id`,
            AllowHTTPMethods: []string{"delete"},
            MethodParams: param.Make(),
            Filters: nil,
            Params: nil})

    beego.GlobalControllerRouter["accounts_api/controllers:AccountsController"] = append(beego.GlobalControllerRouter["accounts_api/controllers:AccountsController"],
        beego.ControllerComments{
            Method: "CalculatePrice",
            Router: `/calculate-price`,
            AllowHTTPMethods: []string{"post"},
            MethodParams: param.Make(),
            Filters: nil,
            Params: nil})

    beego.GlobalControllerRouter["accounts_api/controllers:AccountsController"] = append(beego.GlobalControllerRouter["accounts_api/controllers:AccountsController"],
        beego.ControllerComments{
            Method: "UpdateAccount",
            Router: `/update-account`,
            AllowHTTPMethods: []string{"post"},
            MethodParams: param.Make(),
            Filters: nil,
            Params: nil})

    beego.GlobalControllerRouter["accounts_api/controllers:ActivityLogsController"] = append(beego.GlobalControllerRouter["accounts_api/controllers:ActivityLogsController"],
        beego.ControllerComments{
            Method: "Post",
            Router: `/`,
            AllowHTTPMethods: []string{"post"},
            MethodParams: param.Make(),
            Filters: nil,
            Params: nil})

    beego.GlobalControllerRouter["accounts_api/controllers:ActivityLogsController"] = append(beego.GlobalControllerRouter["accounts_api/controllers:ActivityLogsController"],
        beego.ControllerComments{
            Method: "GetAll",
            Router: `/`,
            AllowHTTPMethods: []string{"get"},
            MethodParams: param.Make(),
            Filters: nil,
            Params: nil})

    beego.GlobalControllerRouter["accounts_api/controllers:ActivityLogsController"] = append(beego.GlobalControllerRouter["accounts_api/controllers:ActivityLogsController"],
        beego.ControllerComments{
            Method: "GetOne",
            Router: `/:id`,
            AllowHTTPMethods: []string{"get"},
            MethodParams: param.Make(),
            Filters: nil,
            Params: nil})

    beego.GlobalControllerRouter["accounts_api/controllers:ActivityLogsController"] = append(beego.GlobalControllerRouter["accounts_api/controllers:ActivityLogsController"],
        beego.ControllerComments{
            Method: "Put",
            Router: `/:id`,
            AllowHTTPMethods: []string{"put"},
            MethodParams: param.Make(),
            Filters: nil,
            Params: nil})

    beego.GlobalControllerRouter["accounts_api/controllers:ActivityLogsController"] = append(beego.GlobalControllerRouter["accounts_api/controllers:ActivityLogsController"],
        beego.ControllerComments{
            Method: "Delete",
            Router: `/:id`,
            AllowHTTPMethods: []string{"delete"},
            MethodParams: param.Make(),
            Filters: nil,
            Params: nil})

    beego.GlobalControllerRouter["accounts_api/controllers:UsersController"] = append(beego.GlobalControllerRouter["accounts_api/controllers:UsersController"],
        beego.ControllerComments{
            Method: "Post",
            Router: `/`,
            AllowHTTPMethods: []string{"post"},
            MethodParams: param.Make(),
            Filters: nil,
            Params: nil})

    beego.GlobalControllerRouter["accounts_api/controllers:UsersController"] = append(beego.GlobalControllerRouter["accounts_api/controllers:UsersController"],
        beego.ControllerComments{
            Method: "GetAll",
            Router: `/`,
            AllowHTTPMethods: []string{"get"},
            MethodParams: param.Make(),
            Filters: nil,
            Params: nil})

    beego.GlobalControllerRouter["accounts_api/controllers:UsersController"] = append(beego.GlobalControllerRouter["accounts_api/controllers:UsersController"],
        beego.ControllerComments{
            Method: "GetOne",
            Router: `/:id`,
            AllowHTTPMethods: []string{"get"},
            MethodParams: param.Make(),
            Filters: nil,
            Params: nil})

    beego.GlobalControllerRouter["accounts_api/controllers:UsersController"] = append(beego.GlobalControllerRouter["accounts_api/controllers:UsersController"],
        beego.ControllerComments{
            Method: "Put",
            Router: `/:id`,
            AllowHTTPMethods: []string{"put"},
            MethodParams: param.Make(),
            Filters: nil,
            Params: nil})

    beego.GlobalControllerRouter["accounts_api/controllers:UsersController"] = append(beego.GlobalControllerRouter["accounts_api/controllers:UsersController"],
        beego.ControllerComments{
            Method: "Delete",
            Router: `/:id`,
            AllowHTTPMethods: []string{"delete"},
            MethodParams: param.Make(),
            Filters: nil,
            Params: nil})

}
