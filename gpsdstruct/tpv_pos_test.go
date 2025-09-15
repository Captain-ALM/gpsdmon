package gpsdstruct

import (
	"github.com/stratoberry/go-gpsd"
	"github.com/stretchr/testify/assert"
	"math"
	"os"
	"testing"
)

func TestTPVPos(t *testing.T) {
	dir := t.TempDir()
	t.Run("Single", func(t *testing.T) {
		f, err := os.OpenFile(dir+logName, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
		assert.NoError(t, err)
		defer func() { _ = f.Close(); assert.NoError(t, os.Remove(dir+logName)) }()
		assert.NoError(t, SerializeTPVPos(&tStruct, f))
		_ = f.Close()
		var s os.FileInfo
		s, err = os.Stat(dir + logName)
		assert.NoError(t, err)
		assert.True(t, s.Size() <= math.MaxInt && s.Size() > 0)
		assert.Equal(t, int(s.Size()), TPVPosEntrySize)
		f, err = os.Open(dir + logName)
		assert.NoError(t, err)
		var r *gpsd.TPVReport
		r, err = DeserializeTPVPos(f)
		assert.NoError(t, err)
		assert.True(t, TPVPosEquals(&tStruct, r))
	})
	t.Run("Double", func(t *testing.T) {
		f, err := os.OpenFile(dir+logName, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
		assert.NoError(t, err)
		defer func() { _ = f.Close(); assert.NoError(t, os.Remove(dir+logName)) }()
		assert.NoError(t, SerializeTPVPos(&tStruct, f))
		assert.NoError(t, SerializeTPVPos(&tStruct, f))
		_ = f.Close()
		var s os.FileInfo
		s, err = os.Stat(dir + logName)
		assert.NoError(t, err)
		assert.True(t, s.Size() <= math.MaxInt && s.Size() > 0)
		assert.Equal(t, int(s.Size()), TPVPosEntrySize*2)
		f, err = os.Open(dir + logName)
		assert.NoError(t, err)
		var r *gpsd.TPVReport
		r, err = DeserializeTPVPos(f)
		assert.NoError(t, err)
		assert.True(t, TPVPosEquals(&tStruct, r))
		r = nil
		r, err = DeserializeTPVPos(f)
		assert.NoError(t, err)
		assert.True(t, TPVPosEquals(&tStruct, r))
	})
	t.Run("SingleAppendSingle", func(t *testing.T) {
		f, err := os.OpenFile(dir+logName, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
		assert.NoError(t, err)
		defer func() { _ = f.Close(); assert.NoError(t, os.Remove(dir+logName)) }()
		assert.NoError(t, SerializeTPVPos(&tStruct, f))
		_ = f.Close()
		f, err = os.OpenFile(dir+logName, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
		assert.NoError(t, err)
		assert.NoError(t, SerializeTPVPos(&tStruct, f))
		_ = f.Close()
		var s os.FileInfo
		s, err = os.Stat(dir + logName)
		assert.NoError(t, err)
		assert.True(t, s.Size() <= math.MaxInt && s.Size() > 0)
		assert.Equal(t, int(s.Size()), TPVPosEntrySize*2)
		f, err = os.Open(dir + logName)
		assert.NoError(t, err)
		var r *gpsd.TPVReport
		r, err = DeserializeTPVPos(f)
		assert.NoError(t, err)
		assert.True(t, TPVPosEquals(&tStruct, r))
		r = nil
		r, err = DeserializeTPVPos(f)
		assert.NoError(t, err)
		assert.True(t, TPVPosEquals(&tStruct, r))
	})
	t.Run("SingleAppendDouble", func(t *testing.T) {
		f, err := os.OpenFile(dir+logName, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
		assert.NoError(t, err)
		defer func() { _ = f.Close(); assert.NoError(t, os.Remove(dir+logName)) }()
		assert.NoError(t, SerializeTPVPos(&tStruct, f))
		_ = f.Close()
		f, err = os.OpenFile(dir+logName, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
		assert.NoError(t, err)
		assert.NoError(t, SerializeTPVPos(&tStruct, f))
		assert.NoError(t, SerializeTPVPos(&tStruct, f))
		_ = f.Close()
		var s os.FileInfo
		s, err = os.Stat(dir + logName)
		assert.NoError(t, err)
		assert.True(t, s.Size() <= math.MaxInt && s.Size() > 0)
		assert.Equal(t, int(s.Size()), TPVPosEntrySize*3)
		f, err = os.Open(dir + logName)
		assert.NoError(t, err)
		var r *gpsd.TPVReport
		r, err = DeserializeTPVPos(f)
		assert.NoError(t, err)
		assert.True(t, TPVPosEquals(&tStruct, r))
		r = nil
		r, err = DeserializeTPVPos(f)
		assert.NoError(t, err)
		assert.True(t, TPVPosEquals(&tStruct, r))
		r = nil
		r, err = DeserializeTPVPos(f)
		assert.NoError(t, err)
		assert.True(t, TPVPosEquals(&tStruct, r))
	})
	t.Run("SingleAppendDoubleRead4", func(t *testing.T) {
		f, err := os.OpenFile(dir+logName, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
		assert.NoError(t, err)
		defer func() { _ = f.Close(); assert.NoError(t, os.Remove(dir+logName)) }()
		assert.NoError(t, SerializeTPVPos(&tStruct, f))
		_ = f.Close()
		f, err = os.OpenFile(dir+logName, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
		assert.NoError(t, err)
		assert.NoError(t, SerializeTPVPos(&tStruct, f))
		assert.NoError(t, SerializeTPVPos(&tStruct, f))
		_ = f.Close()
		var s os.FileInfo
		s, err = os.Stat(dir + logName)
		assert.NoError(t, err)
		assert.True(t, s.Size() <= math.MaxInt && s.Size() > 0)
		assert.Equal(t, int(s.Size()), TPVPosEntrySize*3)
		f, err = os.Open(dir + logName)
		assert.NoError(t, err)
		var r *gpsd.TPVReport
		r, err = DeserializeTPVPos(f)
		assert.NoError(t, err)
		assert.True(t, TPVPosEquals(&tStruct, r))
		r = nil
		r, err = DeserializeTPVPos(f)
		assert.NoError(t, err)
		assert.True(t, TPVPosEquals(&tStruct, r))
		r = nil
		r, err = DeserializeTPVPos(f)
		assert.NoError(t, err)
		assert.True(t, TPVPosEquals(&tStruct, r))
		r = nil
		r, err = DeserializeTPVPos(f)
		assert.Error(t, err)
		assert.False(t, TPVPosEquals(&tStruct, r))
	})
	t.Run("DoubleRead4", func(t *testing.T) {
		f, err := os.OpenFile(dir+logName, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
		assert.NoError(t, err)
		defer func() { _ = f.Close(); assert.NoError(t, os.Remove(dir+logName)) }()
		assert.NoError(t, SerializeTPVPos(&tStruct, f))
		assert.NoError(t, SerializeTPVPos(&tStruct, f))
		_ = f.Close()
		var s os.FileInfo
		s, err = os.Stat(dir + logName)
		assert.NoError(t, err)
		assert.True(t, s.Size() <= math.MaxInt && s.Size() > 0)
		assert.Equal(t, int(s.Size()), TPVPosEntrySize*2)
		f, err = os.Open(dir + logName)
		assert.NoError(t, err)
		var r *gpsd.TPVReport
		r, err = DeserializeTPVPos(f)
		assert.NoError(t, err)
		assert.True(t, TPVPosEquals(&tStruct, r))
		r = nil
		r, err = DeserializeTPVPos(f)
		assert.NoError(t, err)
		assert.True(t, TPVPosEquals(&tStruct, r))
		r = nil
		r, err = DeserializeTPVPos(f)
		assert.Error(t, err)
		assert.False(t, TPVPosEquals(&tStruct, r))
		r = nil
		r, err = DeserializeTPVPos(f)
		assert.Error(t, err)
		assert.False(t, TPVPosEquals(&tStruct, r))
	})
}
