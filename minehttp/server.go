package minehttp

import (
	"context"
	"fmt"
	"net/http"

	"github.com/gorilla/mux"
)

type mineHttpServer struct {
	handlers   *mineHttpHandlers
	httpServer *http.Server
	ctx        context.Context
}

func NewMineHttpServer(handlers *mineHttpHandlers) *mineHttpServer {
	return &mineHttpServer{
		handlers:   handlers,
		ctx:        handlers.MineCompany.Ctx,
		httpServer: &http.Server{},
	}
}

func (s *mineHttpServer) StartServer(addr string) error {
	router := mux.NewRouter()

	router.Path("/info/miners").Methods("GET").HandlerFunc(s.handlers.HandleGetMinersInfo)
	router.Path("/info/equipment").Methods("GET").HandlerFunc(s.handlers.HandleGetAvailableEquipmentInfo)

	router.Path("/company").Methods("GET").HandlerFunc(s.handlers.HandleGetCompanyStatistics)
	router.Path("/company/finish").Methods("TRACE").HandlerFunc(s.handlers.HandleSendEndgameRequest)

	router.Path("/company/miners").Methods("POST").HandlerFunc(s.handlers.HandleHireMiner)
	router.Path("/company/miners").Methods("GET").Queries("class", "{class:[A-Za-z]+}").HandlerFunc(s.handlers.HandleGetWorkingMiners)
	router.Path("/company/miners").Methods("GET").HandlerFunc(s.handlers.HandleGetWorkingMiners)

	router.Path("/company/equipment").Methods("POST").HandlerFunc(s.handlers.HandleBuyEquipment)
	router.Path("/company/equipment").Methods("GET").Queries("purchased", "{purchased:[A-Za-z]+}").HandlerFunc(s.handlers.HandleGetCompanyEquipment)

	go func() {
		if _, ok := <-s.ctx.Done(); !ok {
			if err := s.httpServer.Shutdown(s.ctx); err != nil {
				fmt.Println(err)
			}
		}
	}()

	s.httpServer.Addr = addr
	s.httpServer.Handler = router
	if err := s.httpServer.ListenAndServe(); err != nil {
		return err
	}

	return nil
}
