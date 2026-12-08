package lpc

import (
	"testing"
	"time"

	"github.com/enbility/eebus-go/api"
	"github.com/enbility/eebus-go/features/server"
	"github.com/enbility/eebus-go/mocks"
	"github.com/enbility/eebus-go/service"
	"github.com/enbility/eebus-go/usecases/internal"
	shipapi "github.com/enbility/ship-go/api"
	"github.com/enbility/ship-go/cert"
	spineapi "github.com/enbility/spine-go/api"
	"github.com/enbility/spine-go/model"
	"github.com/enbility/spine-go/util"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

// The nominal max characteristic has to be found when it is not on electrical
// connection 0, e.g. when MPC was added before LPC and created electrical connection 1.
func TestCsLPC_NominalMaxWithExistingElectricalConnection(t *testing.T) {
	certificate, _ := cert.CreateCertificate("test", "test", "DE", "test")
	configuration, _ := api.NewConfiguration(
		"test", "test", "test", "test",
		[]shipapi.DeviceCategoryType{shipapi.DeviceCategoryTypeHVAC},
		model.DeviceTypeTypeHeatgenerationSystem,
		[]model.EntityTypeType{model.EntityTypeTypeHeatPumpAppliance},
		9999, certificate, time.Second*4, nil, nil)

	serviceHandler := mocks.NewServiceReaderInterface(t)
	serviceHandler.EXPECT().ServicePairingDetailUpdate(mock.Anything, mock.Anything).Return().Maybe()
	eebusService := service.NewService(configuration, serviceHandler)
	require.Nil(t, eebusService.Setup())

	localEntity := eebusService.LocalDevice().EntityForType(model.EntityTypeTypeHeatPumpAppliance)
	addElectricalConnectionWithPowerTotal(t, localEntity, 1)

	sut := NewLPC(localEntity, nil)

	// the characteristic is only added by AddFeatures
	assert.ErrorIs(t, sut.SetConsumptionNominalMax(10), api.ErrDataNotAvailable)

	require.Nil(t, sut.AddFeatures())

	ec, err := server.NewElectricalConnection(localEntity)
	require.Nil(t, err)
	chars, err := ec.GetCharacteristicsForFilter(model.ElectricalConnectionCharacteristicDataType{
		CharacteristicType: util.Ptr(model.ElectricalConnectionCharacteristicTypeTypePowerConsumptionNominalMax),
	})
	require.Nil(t, err)
	require.Len(t, chars, 1)
	assert.Equal(t, model.ElectricalConnectionIdType(1), *chars[0].ElectricalConnectionId)

	value, err := sut.ConsumptionNominalMax()
	assert.NotNil(t, err)
	assert.Equal(t, 0.0, value)

	assert.Nil(t, sut.SetConsumptionNominalMax(10))

	value, err = sut.ConsumptionNominalMax()
	assert.Nil(t, err)
	assert.Equal(t, 10.0, value)
}

// adds an AC consume electrical connection with an AC power total parameter, like
// MPC does, and asserts that it got the expected electrical connection id
func addElectricalConnectionWithPowerTotal(
	t *testing.T,
	localEntity spineapi.EntityLocalInterface,
	expectedId model.ElectricalConnectionIdType,
) {
	f := localEntity.GetOrAddFeature(model.FeatureTypeTypeElectricalConnection, model.RoleTypeServer)
	f.AddFunctionType(model.FunctionTypeElectricalConnectionDescriptionListData, true, false)
	f.AddFunctionType(model.FunctionTypeElectricalConnectionParameterDescriptionListData, true, false)

	ec, err := server.NewElectricalConnection(localEntity)
	require.Nil(t, err)

	ecId, err := ec.GetOrAddIdForDescription(model.ElectricalConnectionDescriptionDataType{
		PowerSupplyType:         util.Ptr(model.ElectricalConnectionVoltageTypeTypeAc),
		PositiveEnergyDirection: util.Ptr(model.EnergyDirectionTypeConsume),
	})
	require.Nil(t, err)
	require.Equal(t, expectedId, *ecId)

	paramId := ec.AddParameterDescription(model.ElectricalConnectionParameterDescriptionDataType{
		ElectricalConnectionId: ecId,
		MeasurementId:          util.Ptr(internal.GetPowerTotalMeasurementId(localEntity)),
		VoltageType:            util.Ptr(model.ElectricalConnectionVoltageTypeTypeAc),
		AcMeasurementType:      util.Ptr(model.ElectricalConnectionAcMeasurementTypeTypeReal),
	})
	require.NotNil(t, paramId)
}
