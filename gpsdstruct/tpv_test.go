package gpsdstruct

import (
	"github.com/stratoberry/go-gpsd"
	"github.com/stretchr/testify/assert"
	"math"
	"os"
	"testing"
	"time"
)

var tStruct = gpsd.TPVReport{
	Class:  "TPV",
	Tag:    "",
	Device: "",
	Mode:   gpsd.NoFix,
	Time:   time.UnixMilli(0),
	Ept:    0.1,
	Lat:    0.2,
	Lon:    1.3,
	Alt:    10.4,
	Epx:    25.5,
	Epy:    50.6,
	Epv:    100.7,
	Track:  150.8,
	Speed:  1000.9,
	Climb:  -0.1,
	Epd:    -2.2,
	Eps:    -9.3,
	Epc:    -177.4,
	Eph:    -1245.5,
}

var logName = "/gps-test.log"

func TestTPV(t *testing.T) {
	dir := t.TempDir()
	t.Run("Single", func(t *testing.T) {
		f, err := os.OpenFile(dir+logName, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
		assert.NoError(t, err)
		defer func() { _ = f.Close(); assert.NoError(t, os.Remove(dir+logName)) }()
		assert.NoError(t, SerializeTPV(&tStruct, f))
		_ = f.Close()
		var s os.FileInfo
		s, err = os.Stat(dir + logName)
		assert.NoError(t, err)
		assert.True(t, s.Size() <= math.MaxInt && s.Size() > 0)
		assert.Equal(t, int(s.Size()), TPVEntrySize)
		f, err = os.Open(dir + logName)
		assert.NoError(t, err)
		var r *gpsd.TPVReport
		r, err = DeserializeTPV(f)
		assert.NoError(t, err)
		assert.True(t, TPVEquals(&tStruct, r))
	})
	t.Run("Double", func(t *testing.T) {
		f, err := os.OpenFile(dir+logName, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
		assert.NoError(t, err)
		defer func() { _ = f.Close(); assert.NoError(t, os.Remove(dir+logName)) }()
		assert.NoError(t, SerializeTPV(&tStruct, f))
		assert.NoError(t, SerializeTPV(&tStruct, f))
		_ = f.Close()
		var s os.FileInfo
		s, err = os.Stat(dir + logName)
		assert.NoError(t, err)
		assert.True(t, s.Size() <= math.MaxInt && s.Size() > 0)
		assert.Equal(t, int(s.Size()), TPVEntrySize*2)
		f, err = os.Open(dir + logName)
		assert.NoError(t, err)
		var r *gpsd.TPVReport
		r, err = DeserializeTPV(f)
		assert.NoError(t, err)
		assert.True(t, TPVEquals(&tStruct, r))
		r = nil
		r, err = DeserializeTPV(f)
		assert.NoError(t, err)
		assert.True(t, TPVEquals(&tStruct, r))
	})
	t.Run("SingleAppendSingle", func(t *testing.T) {
		f, err := os.OpenFile(dir+logName, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
		assert.NoError(t, err)
		defer func() { _ = f.Close(); assert.NoError(t, os.Remove(dir+logName)) }()
		assert.NoError(t, SerializeTPV(&tStruct, f))
		_ = f.Close()
		f, err = os.OpenFile(dir+logName, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
		assert.NoError(t, err)
		assert.NoError(t, SerializeTPV(&tStruct, f))
		_ = f.Close()
		var s os.FileInfo
		s, err = os.Stat(dir + logName)
		assert.NoError(t, err)
		assert.True(t, s.Size() <= math.MaxInt && s.Size() > 0)
		assert.Equal(t, int(s.Size()), TPVEntrySize*2)
		f, err = os.Open(dir + logName)
		assert.NoError(t, err)
		var r *gpsd.TPVReport
		r, err = DeserializeTPV(f)
		assert.NoError(t, err)
		assert.True(t, TPVEquals(&tStruct, r))
		r = nil
		r, err = DeserializeTPV(f)
		assert.NoError(t, err)
		assert.True(t, TPVEquals(&tStruct, r))
	})
	t.Run("SingleAppendDouble", func(t *testing.T) {
		f, err := os.OpenFile(dir+logName, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
		assert.NoError(t, err)
		defer func() { _ = f.Close(); assert.NoError(t, os.Remove(dir+logName)) }()
		assert.NoError(t, SerializeTPV(&tStruct, f))
		_ = f.Close()
		f, err = os.OpenFile(dir+logName, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
		assert.NoError(t, err)
		assert.NoError(t, SerializeTPV(&tStruct, f))
		assert.NoError(t, SerializeTPV(&tStruct, f))
		_ = f.Close()
		var s os.FileInfo
		s, err = os.Stat(dir + logName)
		assert.NoError(t, err)
		assert.True(t, s.Size() <= math.MaxInt && s.Size() > 0)
		assert.Equal(t, int(s.Size()), TPVEntrySize*3)
		f, err = os.Open(dir + logName)
		assert.NoError(t, err)
		var r *gpsd.TPVReport
		r, err = DeserializeTPV(f)
		assert.NoError(t, err)
		assert.True(t, TPVEquals(&tStruct, r))
		r = nil
		r, err = DeserializeTPV(f)
		assert.NoError(t, err)
		assert.True(t, TPVEquals(&tStruct, r))
		r = nil
		r, err = DeserializeTPV(f)
		assert.NoError(t, err)
		assert.True(t, TPVEquals(&tStruct, r))
	})
	t.Run("SingleAppendDoubleRead4", func(t *testing.T) {
		f, err := os.OpenFile(dir+logName, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
		assert.NoError(t, err)
		defer func() { _ = f.Close(); assert.NoError(t, os.Remove(dir+logName)) }()
		assert.NoError(t, SerializeTPV(&tStruct, f))
		_ = f.Close()
		f, err = os.OpenFile(dir+logName, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
		assert.NoError(t, err)
		assert.NoError(t, SerializeTPV(&tStruct, f))
		assert.NoError(t, SerializeTPV(&tStruct, f))
		_ = f.Close()
		var s os.FileInfo
		s, err = os.Stat(dir + logName)
		assert.NoError(t, err)
		assert.True(t, s.Size() <= math.MaxInt && s.Size() > 0)
		assert.Equal(t, int(s.Size()), TPVEntrySize*3)
		f, err = os.Open(dir + logName)
		assert.NoError(t, err)
		var r *gpsd.TPVReport
		r, err = DeserializeTPV(f)
		assert.NoError(t, err)
		assert.True(t, TPVEquals(&tStruct, r))
		r = nil
		r, err = DeserializeTPV(f)
		assert.NoError(t, err)
		assert.True(t, TPVEquals(&tStruct, r))
		r = nil
		r, err = DeserializeTPV(f)
		assert.NoError(t, err)
		assert.True(t, TPVEquals(&tStruct, r))
		r = nil
		r, err = DeserializeTPV(f)
		assert.Error(t, err)
		assert.False(t, TPVEquals(&tStruct, r))
	})
	t.Run("DoubleRead4", func(t *testing.T) {
		f, err := os.OpenFile(dir+logName, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
		assert.NoError(t, err)
		defer func() { _ = f.Close(); assert.NoError(t, os.Remove(dir+logName)) }()
		assert.NoError(t, SerializeTPV(&tStruct, f))
		assert.NoError(t, SerializeTPV(&tStruct, f))
		_ = f.Close()
		var s os.FileInfo
		s, err = os.Stat(dir + logName)
		assert.NoError(t, err)
		assert.True(t, s.Size() <= math.MaxInt && s.Size() > 0)
		assert.Equal(t, int(s.Size()), TPVEntrySize*2)
		f, err = os.Open(dir + logName)
		assert.NoError(t, err)
		var r *gpsd.TPVReport
		r, err = DeserializeTPV(f)
		assert.NoError(t, err)
		assert.True(t, TPVEquals(&tStruct, r))
		r = nil
		r, err = DeserializeTPV(f)
		assert.NoError(t, err)
		assert.True(t, TPVEquals(&tStruct, r))
		r = nil
		r, err = DeserializeTPV(f)
		assert.Error(t, err)
		assert.False(t, TPVEquals(&tStruct, r))
		r = nil
		r, err = DeserializeTPV(f)
		assert.Error(t, err)
		assert.False(t, TPVEquals(&tStruct, r))
	})
}

func TestTPVToTPVPos(t *testing.T) {
	t.Run("Nil", func(t *testing.T) {
		assert.Nil(t, TPVToTPVPos(nil))
	})
	t.Run("Example", func(t *testing.T) {
		ntpv := TPVToTPVPos(&tStruct)
		assert.NotNil(t, ntpv)
		assert.False(t, TPVEquals(&tStruct, ntpv))
		assert.True(t, TPVPosEquals(&tStruct, ntpv))
	})
}
