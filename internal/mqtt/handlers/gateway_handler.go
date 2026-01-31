package handlers

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/climatenextgen/POC_code/internal/database/repositories"
	"github.com/climatenextgen/POC_code/internal/models/devices"
	"github.com/climatenextgen/POC_code/internal/models/telemetry/payloads"
	"github.com/climatenextgen/POC_code/internal/models/telemetry/stored"
	"github.com/climatenextgen/POC_code/internal/utils"
	"github.com/climatenextgen/POC_code/pkg/logger"
)

// GatewayHandler processes gateway telemetry (which includes optimizer data)
type GatewayHandler struct {
	gatewayRepo      *repositories.GatewayRepository
	telemetryGWRepo  *repositories.TelemetryGatewayRepository
	telemetryOptRepo *repositories.TelemetryOptimizerRepository
	optimizerRepo    *repositories.OptimizerRepository
	locationRepo     *repositories.LocationRepository
	stateRepo        *repositories.StateRepository
	logger           logger.Logger
}

// NewGatewayHandler creates a new gateway handler
func NewGatewayHandler(
	gatewayRepo *repositories.GatewayRepository,
	telemetryGWRepo *repositories.TelemetryGatewayRepository,
	telemetryOptRepo *repositories.TelemetryOptimizerRepository,
	optimizerRepo *repositories.OptimizerRepository,
	locationRepo *repositories.LocationRepository,
	stateRepo *repositories.StateRepository,
	logger logger.Logger,
) *GatewayHandler {
	return &GatewayHandler{
		gatewayRepo:      gatewayRepo,
		telemetryGWRepo:  telemetryGWRepo,
		telemetryOptRepo: telemetryOptRepo,
		optimizerRepo:    optimizerRepo,
		locationRepo:     locationRepo,
		stateRepo:        stateRepo,
		logger:           logger,
	}
}

// Handle processes gateway telemetry with multiple optimizer data
func (h *GatewayHandler) Handle(ctx context.Context, gatewayID string, payload []byte) error {
	var p payloads.GatewayPayload

	if err := json.Unmarshal(payload, &p); err != nil {
		h.logger.WithError(err).Errorf("Failed to parse gateway telemetry JSON")
		return fmt.Errorf("parse error: %w", err)
	}

	// Validate required fields
	if p.GatewayID == "" {
		h.logger.Warnf("Gateway telemetry missing GatewayID")
		return fmt.Errorf("missing GatewayID")
	}

	h.logger.Debugf("Processing gateway telemetry: gateway_id=%s, optimizers=%d",
		p.GatewayID, len(p.OptimizerDetails))

	// ========================================
	// Get hierarchy from database
	// ========================================
	gateway, err := h.gatewayRepo.GetByID(ctx, p.GatewayID)
	if err != nil {
		h.logger.WithError(err).Errorf("Failed to fetch gateway %s", p.GatewayID)
		return err
	}

	locationID := gateway.LocationID

	location, err := h.locationRepo.GetByID(ctx, locationID)
	if err != nil {
		h.logger.WithError(err).Errorf("Failed to fetch location")
		return err
	}

	stateID := location.StateID

	state, err := h.stateRepo.GetByID(ctx, stateID)
	if err != nil {
		h.logger.WithError(err).Errorf("Failed to fetch state")
		return err
	}

	organizationID := state.OrganizationID
	ts := utils.UnixToTimestampTZ(p.TimeStamp)

	// ========================================
	// Insert Gateway Telemetry
	// ========================================
	gatewayTelemetry := &stored.TelemetryGateway{
		Time:             ts,
		GatewayID:        p.GatewayID,
		LocationID:       locationID,
		StateID:          stateID,
		OrganizationID:   organizationID,
		KVAH:             utils.ParseFloat(p.KVAH),
		KWH:              utils.ParseFloat(p.KWH),
		PowerFactor:      utils.ParseFloat(p.PF),
		Ph1Voltage:       utils.ParseFloat(p.Phases["Ph1"].Voltage),
		Ph1Current:       utils.ParseFloat(p.Phases["Ph1"].Current),
		Ph1ActivePower:   utils.ParseFloat(p.Phases["Ph1"].ActivePower),
		Ph1ApparentPower: utils.ParseFloat(p.Phases["Ph1"].ApparentPower),
		Ph1PowerFactor:   utils.ParseFloat(p.Phases["Ph1"].PowerFactor),
		Ph2Voltage:       utils.ParseFloat(p.Phases["Ph2"].Voltage),
		Ph2Current:       utils.ParseFloat(p.Phases["Ph2"].Current),
		Ph2ActivePower:   utils.ParseFloat(p.Phases["Ph2"].ActivePower),
		Ph2ApparentPower: utils.ParseFloat(p.Phases["Ph2"].ApparentPower),
		Ph2PowerFactor:   utils.ParseFloat(p.Phases["Ph2"].PowerFactor),
		Ph3Voltage:       utils.ParseFloat(p.Phases["Ph3"].Voltage),
		Ph3Current:       utils.ParseFloat(p.Phases["Ph3"].Current),
		Ph3ActivePower:   utils.ParseFloat(p.Phases["Ph3"].ActivePower),
		Ph3ApparentPower: utils.ParseFloat(p.Phases["Ph3"].ApparentPower),
		Ph3PowerFactor:   utils.ParseFloat(p.Phases["Ph3"].PowerFactor),
	}

	if err := h.telemetryGWRepo.Insert(ctx, gatewayTelemetry); err != nil {
		h.logger.WithError(err).Errorf("Failed to insert gateway telemetry")
		return err
	}

	h.logger.Debugf("✓ Inserted gateway telemetry")

	// ========================================
	// Insert Optimizer Telemetry
	// (Multiple optimizers in one packet)
	// ========================================
	for idx := range p.OptimizerDetails {
		od := &p.OptimizerDetails[idx]

		if od.OptimizerID == "" {
			h.logger.Warnf("Optimizer missing OptimizerID, skipping")
			continue
		}

		h.logger.Debugf("Processing optimizer: %s", od.OptimizerID)

		optimizerTS := utils.UnixToTimestampTZ(od.TimeStamp)

		// Upsert optimizer master record
		optimizer := &devices.Optimizer{
			OptimizerID:     od.OptimizerID,
			GatewayID:       p.GatewayID,
			FirmwareVersion: od.FirmwareVersion,
			Status:          "active",
		}

		if err := h.optimizerRepo.Upsert(ctx, optimizer); err != nil {
			h.logger.WithError(err).Warnf("Failed to upsert optimizer %s", od.OptimizerID)
			// Continue anyway - don't fail on optimizer master upsert
		}

		// Insert optimizer telemetry
		optimizerTelemetry := &stored.TelemetryOptimizer{
			Time:            optimizerTS,
			OptimizerID:     od.OptimizerID,
			GatewayID:       p.GatewayID,
			LocationID:      locationID,
			StateID:         stateID,
			OrganizationID:  organizationID,
			RoomTemperature: utils.ParseFloat(od.RoomTemperature),
			RoomTempVoltage: utils.ParseFloat(od.RoomTempVoltage),
			CoilTemperature: utils.ParseFloat(od.CoilTemperature),
			CoilTempVoltage: utils.ParseFloat(od.CoilTempVoltage),
			Humidity:        utils.ParseFloat(od.Humidity),
			AcStatus:        od.AcStatus,
			OptimizerMode:   od.OptimizerMode,
			CompStatus:      od.CompStatus,
		}

		if err := h.telemetryOptRepo.Insert(ctx, optimizerTelemetry); err != nil {
			h.logger.WithError(err).Errorf("Failed to insert optimizer telemetry for %s", od.OptimizerID)
			return err
		}

		h.logger.Debugf("✓ Inserted optimizer telemetry:  %s", od.OptimizerID)
	}

	h.logger.Infof("✓ Processed gateway telemetry: gateway_id=%s, optimizers=%d",
		p.GatewayID, len(p.OptimizerDetails))

	return nil
}
