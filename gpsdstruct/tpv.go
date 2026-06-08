package gpsdstruct

import (
	"encoding/binary"
	"errors"
	"github.com/stratoberry/go-gpsd"
	"io"
	"time"
)

var ErrEntryNil = errors.New("EntryNil")
var EntryNil = ErrEntryNil

var GPSMinTime = time.Unix(315964800, 0)

// EntrySizeTPVExt is the extra length required by a TPVEntry over a TPVPosEntry
const EntrySizeTPVExt = 48
const TPVEntrySize = TPVPosEntrySize + EntrySizeTPVExt

// SerializeTPV Serializes the data fields of the gpsd.TPVReport but not the metadata fields such as Device
func SerializeTPV(r *gpsd.TPVReport, writer io.Writer) error {
	if r == nil {
		return ErrEntryNil
	}

	dataLeft := EntrySizeTPVExt
	defer func() {
		if dataLeft > 0 {
			_, _ = writer.Write(make([]byte, dataLeft))
		}
	}()

	err := SerializeTPVPos(r, writer)
	if err != nil {
		return err
	}

	err = binary.Write(writer, binary.BigEndian, r.Track)
	if err != nil {
		return err
	}
	dataLeft = dataLeft - 8

	err = binary.Write(writer, binary.BigEndian, r.Speed)
	if err != nil {
		return err
	}
	dataLeft = dataLeft - 8

	err = binary.Write(writer, binary.BigEndian, r.Climb)
	if err != nil {
		return err
	}
	dataLeft = dataLeft - 8

	err = binary.Write(writer, binary.BigEndian, r.Epd)
	if err != nil {
		return err
	}
	dataLeft = dataLeft - 8

	err = binary.Write(writer, binary.BigEndian, r.Eps)
	if err != nil {
		return err
	}
	dataLeft = dataLeft - 8

	err = binary.Write(writer, binary.BigEndian, r.Epc)
	if err != nil {
		return err
	}
	dataLeft = dataLeft - 8

	return nil
}

// DeserializeTPV Deserializes the data fields of the gpsd.TPVReport but not the metadata fields such as Device
func DeserializeTPV(reader io.Reader) (r *gpsd.TPVReport, err error) {
	r, err = DeserializeTPVPos(reader)
	if err != nil {
		return r, err
	}

	var f float64

	err = binary.Read(reader, binary.BigEndian, &f)
	if err != nil {
		return r, err
	}
	r.Track = f

	err = binary.Read(reader, binary.BigEndian, &f)
	if err != nil {
		return r, err
	}
	r.Speed = f

	err = binary.Read(reader, binary.BigEndian, &f)
	if err != nil {
		return r, err
	}
	r.Climb = f

	err = binary.Read(reader, binary.BigEndian, &f)
	if err != nil {
		return r, err
	}
	r.Epd = f

	err = binary.Read(reader, binary.BigEndian, &f)
	if err != nil {
		return r, err
	}
	r.Eps = f

	err = binary.Read(reader, binary.BigEndian, &f)
	if err != nil {
		return r, err
	}
	r.Epc = f

	return r, nil
}

// TPVEquals checks if the data fields of a gpsd.TPVReport are equal but not the metadata fields such as Device
func TPVEquals(r1 *gpsd.TPVReport, r2 *gpsd.TPVReport) bool {
	if r1 == r2 {
		return true
	}
	if r1 == nil || r2 == nil {
		return false
	}
	return r1.Mode == r2.Mode && r1.Time.Equal(r2.Time) &&
		r1.Ept == r2.Ept && r1.Lat == r2.Lat &&
		r1.Lon == r2.Lon && r1.Alt == r2.Alt &&
		r1.Epx == r2.Epx && r1.Epy == r2.Epy &&
		r1.Epv == r2.Epv && r1.Track == r2.Track &&
		r1.Speed == r2.Speed && r1.Climb == r2.Climb &&
		r1.Epd == r2.Epd && r1.Eps == r2.Eps &&
		r1.Epc == r2.Epc && r1.Eph == r2.Eph
}

// TPVToTPVPos returns a TPVPos only version of the passed gpsd.TPVReport
func TPVToTPVPos(r *gpsd.TPVReport) *gpsd.TPVReport {
	if r == nil {
		return nil
	}
	return &gpsd.TPVReport{
		Mode: r.Mode,
		Time: r.Time,
		Ept:  r.Ept,
		Lat:  r.Lat,
		Lon:  r.Lon,
		Alt:  r.Alt,
		Epx:  r.Epx,
		Epy:  r.Epy,
		Epv:  r.Epv,
		Eph:  r.Eph,
	}
}
