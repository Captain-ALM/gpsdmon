package gpsdstruct

import (
	"encoding/binary"
	"github.com/stratoberry/go-gpsd"
	"io"
	"time"
)

const TPVPosEntrySize = 73

// SerializeTPVPos Serializes the data fields, for position only and not speed or direction, of the gpsd.TPVReport but not the metadata fields such as Device
func SerializeTPVPos(r *gpsd.TPVReport, writer io.Writer) error {
	if r == nil {
		return ErrEntryNil
	}

	dataLeft := TPVPosEntrySize
	defer func() {
		if dataLeft > 0 {
			_, _ = writer.Write(make([]byte, dataLeft))
		}
	}()

	var err error = nil
	_, err = writer.Write([]byte{byte(r.Mode)})
	if err != nil {
		return err
	}
	dataLeft--

	err = binary.Write(writer, binary.BigEndian, r.Time.UnixMilli())
	if err != nil {
		return err
	}
	dataLeft = dataLeft - 8

	err = binary.Write(writer, binary.BigEndian, r.Ept)
	if err != nil {
		return err
	}
	dataLeft = dataLeft - 8

	err = binary.Write(writer, binary.BigEndian, r.Lat)
	if err != nil {
		return err
	}
	dataLeft = dataLeft - 8

	err = binary.Write(writer, binary.BigEndian, r.Lon)
	if err != nil {
		return err
	}
	dataLeft = dataLeft - 8

	err = binary.Write(writer, binary.BigEndian, r.Alt)
	if err != nil {
		return err
	}
	dataLeft = dataLeft - 8

	err = binary.Write(writer, binary.BigEndian, r.Epx)
	if err != nil {
		return err
	}
	dataLeft = dataLeft - 8

	err = binary.Write(writer, binary.BigEndian, r.Epy)
	if err != nil {
		return err
	}
	dataLeft = dataLeft - 8

	err = binary.Write(writer, binary.BigEndian, r.Epv)
	if err != nil {
		return err
	}
	dataLeft = dataLeft - 8

	err = binary.Write(writer, binary.BigEndian, r.Eph)
	if err != nil {
		return err
	}
	dataLeft = dataLeft - 8
	return nil
}

// DeserializeTPVPos Deserializes the data fields, for position only and not speed or direction, of the gpsd.TPVReport but not the metadata fields such as Device
func DeserializeTPVPos(reader io.Reader) (r *gpsd.TPVReport, err error) {
	r = &gpsd.TPVReport{Class: "TPV"}
	b := []byte{0}
	_, err = io.ReadFull(reader, b)
	if err != nil {
		return r, err
	}

	r.Mode = gpsd.Mode(b[0])
	var t int64 = 0
	err = binary.Read(reader, binary.BigEndian, &t)
	if err != nil {
		return r, err
	}
	r.Time = time.UnixMilli(t)

	var f float64

	err = binary.Read(reader, binary.BigEndian, &f)
	if err != nil {
		return r, err
	}
	r.Ept = f

	err = binary.Read(reader, binary.BigEndian, &f)
	if err != nil {
		return r, err
	}
	r.Lat = f

	err = binary.Read(reader, binary.BigEndian, &f)
	if err != nil {
		return r, err
	}
	r.Lon = f

	err = binary.Read(reader, binary.BigEndian, &f)
	if err != nil {
		return r, err
	}
	r.Alt = f

	err = binary.Read(reader, binary.BigEndian, &f)
	if err != nil {
		return r, err
	}
	r.Epx = f

	err = binary.Read(reader, binary.BigEndian, &f)
	if err != nil {
		return r, err
	}
	r.Epy = f

	err = binary.Read(reader, binary.BigEndian, &f)
	if err != nil {
		return r, err
	}
	r.Epv = f

	err = binary.Read(reader, binary.BigEndian, &f)
	if err != nil {
		return r, err
	}
	r.Eph = f

	return r, nil
}

// TPVPosEquals checks if the data fields, for position only and not speed or direction, of a gpsd.TPVReport are equal but not the metadata fields such as Device
func TPVPosEquals(r1 *gpsd.TPVReport, r2 *gpsd.TPVReport) bool {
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
		r1.Epv == r2.Epv && r1.Eph == r2.Eph
}
