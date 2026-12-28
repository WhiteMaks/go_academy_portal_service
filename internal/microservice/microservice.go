package microservice

import (
	"strconv"
	"time"

	"github.com/WhiteMaks/go_academy_portal_service/autogenerate/database"
	"github.com/WhiteMaks/go_academy_portal_service/internal/controller"
	"github.com/WhiteMaks/go_academy_portal_service/internal/middleware"
	"github.com/WhiteMaks/go_academy_portal_service/internal/model"
	"github.com/WhiteMaks/go_academy_portal_service/internal/repository"
	"github.com/WhiteMaks/go_academy_portal_service/internal/route"
	"github.com/WhiteMaks/go_academy_portal_service/internal/service"
	"github.com/WhiteMaks/go_academy_portal_service/util"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

type Microservice struct {
	address    string
	store      database.Store
	tokenMaker util.TokenMaker
	Router     *gin.Engine
}

func NewMicroservice(config util.Microservice, store database.Store) *Microservice {
	if err := util.RegisterBindingValidators(); err != nil {
		panic(err)
	}
	if err := model.RegisterAthleteBindingValidatorsFromGin(); err != nil {
		panic(err)
	}
	if err := model.RegisterCoachBindingValidatorsFromGin(); err != nil {
		panic(err)
	}
	if err := model.RegisterBranchBindingValidatorsFromGin(); err != nil {
		panic(err)
	}
	if err := model.RegisterHallBindingValidatorsFromGin(); err != nil {
		panic(err)
	}
	if err := model.RegisterGroupBindingValidatorsFromGin(); err != nil {
		panic(err)
	}
	if err := model.RegisterSpecializationBindingValidatorsFromGin(); err != nil {
		panic(err)
	}

	tokenMaker := util.NewJWTTokenMaker(config.TokenKey, config.TokenLifeTime)

	ms := &Microservice{
		store:      store,
		tokenMaker: tokenMaker,
		address:    "0.0.0.0:" + strconv.Itoa(config.Port),
	}

	userRepository := repository.NewUserRepository(ms.store)
	athleteRepository := repository.NewAthleteRepository(ms.store)
	coachRepository := repository.NewCoachRepository(ms.store)
	branchRepository := repository.NewBranchRepository(ms.store)
	hallRepository := repository.NewHallRepository(ms.store)
	groupRepository := repository.NewGroupRepository(ms.store)
	attendanceRepository := repository.NewAttendanceRepository(ms.store)
	scheduleRepository := repository.NewScheduleRepository(ms.store)
	dashboardRepository := repository.NewDashboardRepository(ms.store)
	paymentRepository := repository.NewPaymentRepository(ms.store)
	specializationRepository := repository.NewSpecializationRepository(ms.store)

	microserviceService := service.NewMicroserviceService(userRepository)
	userService := service.NewUserService(userRepository, ms.tokenMaker)
	athleteService := service.NewAthleteService(athleteRepository)
	coachService := service.NewCoachService(coachRepository)
	branchService := service.NewBranchService(branchRepository)
	hallService := service.NewHallService(hallRepository, branchRepository)
	groupService := service.NewGroupService(groupRepository, paymentRepository)
	attendanceService := service.NewAttendanceService(attendanceRepository)
	scheduleService := service.NewScheduleService(scheduleRepository)
	dashboardService := service.NewDashboardService(dashboardRepository)
	paymentService := service.NewPaymentService(paymentRepository)
	specializationService := service.NewSpecializationService(specializationRepository)

	microserviceController := controller.NewMicroserviceController(microserviceService)
	userController := controller.NewUserController(userService)
	athleteController := controller.NewAthleteController(athleteService, paymentService, userService)
	coachController := controller.NewCoachController(coachService, userService)
	branchController := controller.NewBranchController(branchService, userService)
	hallController := controller.NewHallController(hallService, userService)
	groupController := controller.NewGroupController(groupService, paymentService, userService)
	paymentController := controller.NewPaymentController(paymentService, userService)
	attendanceController := controller.NewAttendanceController(attendanceService, userService)
	scheduleController := controller.NewScheduleController(scheduleService, userService)
	dashboardController := controller.NewDashboardController(dashboardService, userService)
	specializationController := controller.NewSpecializationController(specializationService, userService)

	router := gin.New()
	router.Use(gin.Recovery())
	router.Use(middleware.RequestLogging())

	allowOrigins := util.ParseAllowOrigins(config.CorsAllowOrigins)
	if len(allowOrigins) == 0 {
		allowOrigins = []string{
			"http://localhost:3000",
			"http://127.0.0.1:3000",
		}
	}

	router.Use(cors.New(cors.Config{
		AllowOrigins:     allowOrigins,
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	router.GET(route.ApiMicroserviceV1, microserviceController.GetMicroserviceV1)

	router.POST(route.ApiUserTokenV1, userController.GenerateUserTokenV1)
	router.POST(route.ApiUserAdminV1, userController.CreateAdminV1)

	authRoutes := router.Group("/").
		Use(middleware.AuthMiddleware(ms.tokenMaker, userService))

	authRoutes.GET(route.ApiUserV1, userController.GetUserV1)
	authRoutes.POST(route.ApiUserV1, userController.CreateUserV1)

	authRoutes.POST(route.ApiAthleteV1, athleteController.CreateAthleteV1)
	authRoutes.GET(route.ApiAthletesV1, athleteController.GetAthletesV1)
	authRoutes.GET(route.ApiAthleteByIDV1, athleteController.GetAthleteV1)
	authRoutes.PUT(route.ApiAthleteByIDV1, athleteController.UpdateAthleteV1)
	authRoutes.GET(route.ApiAthleteBillingProfileV1, athleteController.GetAthleteBillingProfileV1)
	authRoutes.PATCH(route.ApiAthleteBillingProfileV1, athleteController.PatchAthleteBillingProfileV1)
	authRoutes.GET(route.ApiAthleteFamilyContextV1, athleteController.GetAthleteFamilyContextV1)
	authRoutes.GET(route.ApiAthleteBillingV1, athleteController.GetAthleteBillingV1)
	authRoutes.POST(route.ApiAthleteCancelLatestPaymentV1, athleteController.CancelLatestAthletePaymentV1)
	authRoutes.GET(route.ApiAthleteLinkedPeerCandidatesV1, athleteController.GetAthleteLinkedPeerCandidatesV1)
	authRoutes.GET(route.ApiAthleteLinkedAthletesV1, athleteController.GetAthleteLinkedPeersV1)
	authRoutes.POST(route.ApiAthleteLinkedAthletesV1, athleteController.LinkAthletePeerV1)
	authRoutes.DELETE(route.ApiAthleteLinkedAthleteByPeerV1, athleteController.UnlinkAthletePeerV1)

	authRoutes.POST(route.ApiSpecializationV1, specializationController.CreateSpecializationV1)
	authRoutes.GET(route.ApiSpecializationsV1, specializationController.GetSpecializationsV1)
	authRoutes.GET(route.ApiSpecializationByIDV1, specializationController.GetSpecializationV1)
	authRoutes.PUT(route.ApiSpecializationByIDV1, specializationController.UpdateSpecializationV1)

	authRoutes.POST(route.ApiCoachV1, coachController.CreateCoachV1)
	authRoutes.GET(route.ApiCoachesV1, coachController.GetCoachesV1)
	authRoutes.GET(route.ApiCoachByIDV1, coachController.GetCoachV1)
	authRoutes.PUT(route.ApiCoachByIDV1, coachController.UpdateCoachV1)

	authRoutes.POST(route.ApiBranchV1, branchController.CreateBranchV1)
	authRoutes.GET(route.ApiBranchesV1, branchController.GetBranchesV1)
	authRoutes.GET(route.ApiBranchHallsV1, hallController.GetBranchHallsV1)
	authRoutes.GET(route.ApiBranchByIDV1, branchController.GetBranchV1)
	authRoutes.PUT(route.ApiBranchByIDV1, branchController.UpdateBranchV1)

	authRoutes.POST(route.ApiHallV1, hallController.CreateHallV1)
	authRoutes.GET(route.ApiHallByIDV1, hallController.GetHallV1)
	authRoutes.PUT(route.ApiHallByIDV1, hallController.UpdateHallV1)

	authRoutes.POST(route.ApiGroupV1, groupController.CreateGroupV1)
	authRoutes.GET(route.ApiGroupsV1, groupController.GetGroupsV1)
	authRoutes.GET(route.ApiGroupByIDV1, groupController.GetGroupV1)
	authRoutes.PUT(route.ApiGroupByIDV1, groupController.UpdateGroupV1)

	authRoutes.GET(route.ApiGroupMembersV1, groupController.GetGroupMembersV1)
	authRoutes.GET(route.ApiGroupMemberCandidatesV1, groupController.GetGroupMemberCandidatesV1)
	authRoutes.POST(route.ApiGroupMembersV1, groupController.AddGroupMemberV1)
	authRoutes.DELETE(route.ApiGroupMemberByAthleteV1, groupController.RemoveGroupMemberV1)

	authRoutes.GET(route.ApiGroupAttendanceV1, groupController.GetGroupAttendanceV1)
	authRoutes.PUT(route.ApiGroupAttendanceV1, groupController.PutGroupAttendanceV1)
	authRoutes.GET(route.ApiGroupSessionsV1, groupController.GetGroupTrainingSessionsV1)
	authRoutes.POST(route.ApiGroupSessionsCancelV1, groupController.CancelGroupTrainingSessionsV1)
	authRoutes.POST(route.ApiGroupSessionsRestoreV1, groupController.RestoreGroupTrainingSessionsV1)
	authRoutes.GET(route.ApiGroupPricingV1, groupController.GetGroupPricingV1)
	authRoutes.PUT(route.ApiGroupPricingV1, groupController.PutGroupPricingV1)

	authRoutes.GET(route.ApiPaymentsOverviewV1, paymentController.GetPaymentsOverviewV1)
	authRoutes.POST(route.ApiPaymentRecordsV1, paymentController.PostPaymentRecordV1)

	authRoutes.GET(route.ApiAttendanceSessionsSummaryV1, attendanceController.GetAttendanceSessionsSummaryV1)

	authRoutes.POST(route.ApiGroupScheduleRulesV1, groupController.CreateGroupScheduleRuleV1)
	authRoutes.GET(route.ApiGroupScheduleRulesV1, groupController.GetGroupScheduleRulesV1)
	authRoutes.PUT(route.ApiGroupScheduleRuleByIDV1, groupController.UpdateGroupScheduleRuleV1)
	authRoutes.DELETE(route.ApiGroupScheduleRuleByIDV1, groupController.DeleteGroupScheduleRuleV1)

	authRoutes.GET(route.ApiScheduleEventsV1, scheduleController.GetScheduleEventsV1)
	authRoutes.GET(route.ApiScheduleFilterOptionsV1, scheduleController.GetScheduleFilterOptionsV1)
	authRoutes.GET(route.ApiDashboardBirthdaysV1, dashboardController.GetDashboardBirthdaysV1)

	ms.Router = router

	return ms
}

func (ms *Microservice) Start() error {
	return ms.Router.Run(ms.address)
}
