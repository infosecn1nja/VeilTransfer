package generator

import (
	"encoding/csv"
	"fmt"
	"math/rand"
	"os"
	"time"
)

// KTPData represents synthetic Indonesian identity data.
//
// IMPORTANT:
// This structure is intended for testing/development data only.
// It does not represent a real person or official KTP.
type KTPData struct {
	NIK           string
	Name          string
	PlaceOfBirth  string
	DateOfBirth   string
	Gender        string
	BloodType     string
	Address       string
	RT_RW         string
	Kel_Desa      string
	Kecamatan     string
	Religion      string
	MaritalStatus string
	Occupation    string
	Citizenship   string
	ValidUntil    string
}

// Region represents a consistent administrative hierarchy.
//
// The codes here are sample/test codes.
// Do not use this dataset as an official administrative database.
type Region struct {
	ProvinceCode string
	ProvinceName string

	CityCode string
	CityName string

	DistrictCode string
	DistrictName string

	VillageName string
}

// Sample region data.
//
// This intentionally contains only a small test dataset.
// For production-grade administrative data, use an official
// Kemendagri dataset and keep it separately from the generator.
var regions = []Region{
	{
		ProvinceCode: "33",
		ProvinceName: "Jawa Tengah",
		CityCode:     "74",
		CityName:     "Kota Semarang",
		DistrictCode: "01",
		DistrictName: "Semarang Tengah",
		VillageName:  "Pekunden",
	},
	{
		ProvinceCode: "33",
		ProvinceName: "Jawa Tengah",
		CityCode:     "74",
		CityName:     "Kota Semarang",
		DistrictCode: "02",
		DistrictName: "Semarang Utara",
		VillageName:  "Bandarharjo",
	},
	{
		ProvinceCode: "33",
		ProvinceName: "Jawa Tengah",
		CityCode:     "02",
		CityName:     "Kabupaten Banyumas",
		DistrictCode: "01",
		DistrictName: "Purwokerto Selatan",
		VillageName:  "Karangklesem",
	},
	{
		ProvinceCode: "33",
		ProvinceName: "Jawa Tengah",
		CityCode:     "02",
		CityName:     "Kabupaten Banyumas",
		DistrictCode: "02",
		DistrictName: "Purwokerto Utara",
		VillageName:  "Bancarkembar",
	},
	{
		ProvinceCode: "32",
		ProvinceName: "Jawa Barat",
		CityCode:     "73",
		CityName:     "Kota Bandung",
		DistrictCode: "01",
		DistrictName: "Bandung Wetan",
		VillageName:  "Citarum",
	},
	{
		ProvinceCode: "32",
		ProvinceName: "Jawa Barat",
		CityCode:     "73",
		CityName:     "Kota Bandung",
		DistrictCode: "02",
		DistrictName: "Coblong",
		VillageName:  "Dago",
	},
	{
		ProvinceCode: "31",
		ProvinceName: "DKI Jakarta",
		CityCode:     "71",
		CityName:     "Jakarta Pusat",
		DistrictCode: "01",
		DistrictName: "Gambir",
		VillageName:  "Gambir",
	},
	{
		ProvinceCode: "31",
		ProvinceName: "DKI Jakarta",
		CityCode:     "71",
		CityName:     "Jakarta Pusat",
		DistrictCode: "02",
		DistrictName: "Menteng",
		VillageName:  "Menteng",
	},
	{
		ProvinceCode: "34",
		ProvinceName: "Daerah Istimewa Yogyakarta",
		CityCode:     "71",
		CityName:     "Kota Yogyakarta",
		DistrictCode: "01",
		DistrictName: "Gondomanan",
		VillageName:  "Prawirodirjan",
	},
	{
		ProvinceCode: "34",
		ProvinceName: "Daerah Istimewa Yogyakarta",
		CityCode:     "71",
		CityName:     "Kota Yogyakarta",
		DistrictCode: "02",
		DistrictName: "Jetis",
		VillageName:  "Cokrodiningratan",
	},
}

var (
	maleFirstNames = []string{
		"Ahmad",
		"Herman",
		"Budi",
		"Gunawan",
		"Hendra",
		"Joko",
		"Teguh",
		"Wahyu",
		"Yusuf",
	}

	femaleFirstNames = []string{
		"Dewi",
		"Dwi",
		"Sunarti",
		"Fitri",
		"Indah",
		"Kartika",
		"Lestari",
		"Murni",
		"Putri",
		"Zahra",
	}

	lastNames = []string{
		"Sutrisno",
		"Setiawan",
		"Wahyudi",
		"Hidayat",
		"Wibowo",
		"Santoso",
		"Saputra",
		"Pratama",
		"Purnomo",
		"Wijaya",
	}

	indonesianStreets = []string{
		"Jalan Merdeka",
		"Jalan Sudirman",
		"Jalan Thamrin",
		"Jalan Diponegoro",
		"Jalan Gajah Mada",
	}

	bloodTypes = []string{
		"A",
		"B",
		"AB",
		"O",
	}

	religions = []string{
		"Islam",
		"Kristen",
		"Katolik",
		"Hindu",
		"Buddha",
		"Konghucu",
	}

	maritalStatuses = []string{
		"Kawin",
		"Belum Kawin",
		"Cerai Hidup",
		"Cerai Mati",
	}

	occupations = []string{
		"Pegawai Negeri",
		"Pegawai Swasta",
		"Wiraswasta",
		"Pelajar/Mahasiswa",
		"Buruh",
		"Karyawan Honorer",
		"Wartawan",
		"Guru",
	}

	genders = []string{
		"Laki-Laki",
		"Perempuan",
	}
)

// randInt returns a random integer in the inclusive range [min, max].
func randInt(r *rand.Rand, min, max int) int {
	if min > max {
		min, max = max, min
	}

	return r.Intn(max-min+1) + min
}

// randomItem returns a random item from a string slice.
func randomItem(r *rand.Rand, items []string) string {
	if len(items) == 0 {
		return ""
	}

	return items[r.Intn(len(items))]
}

// randomRegion returns one consistent region hierarchy.
func randomRegion(r *rand.Rand) Region {
	return regions[r.Intn(len(regions))]
}

// randomBirthDate generates a DOB for an age between minAge and maxAge.
//
// The calculation uses actual dates rather than simply subtracting
// years, so the generated person really is within the requested age range.
func randomBirthDate(r *rand.Rand, minAge, maxAge int, now time.Time) time.Time {
	if minAge < 0 {
		minAge = 0
	}

	if maxAge < minAge {
		maxAge = minAge
	}

	latestBirthDate := now.AddDate(-minAge, 0, 0)
	earliestBirthDate := now.AddDate(-maxAge-1, 0, 1)

	days := int(latestBirthDate.Sub(earliestBirthDate).Hours() / 24)

	return earliestBirthDate.AddDate(
		0,
		0,
		randInt(r, 0, days),
	)
}

// generateNIK creates a synthetic 16-digit NIK-shaped identifier.
//
// IMPORTANT:
// This is for test data only.
// It must not be treated as an official NIK.
func generateNIK(
	r *rand.Rand,
	region Region,
	dateOfBirth time.Time,
	gender string,
) string {
	day := dateOfBirth.Day()

	// In the NIK date portion, female birth dates are represented
	// by adding 40 to the day.
	if gender == "Perempuan" {
		day += 40
	}

	datePart := fmt.Sprintf(
		"%02d%02d%02d",
		day,
		int(dateOfBirth.Month()),
		dateOfBirth.Year()%100,
	)

	// Synthetic sequence number.
	sequence := randInt(r, 1, 9999)

	return fmt.Sprintf(
		"%s%s%s%s%04d",
		region.ProvinceCode,
		region.CityCode,
		region.DistrictCode,
		datePart,
		sequence,
	)
}

// generateRandomKTPData generates one synthetic KTP record.
func generateRandomKTPData(r *rand.Rand, now time.Time) KTPData {
	gender := randomItem(r, genders)

	var firstName string

	if gender == "Laki-Laki" {
		firstName = randomItem(r, maleFirstNames)
	} else {
		firstName = randomItem(r, femaleFirstNames)
	}

	lastName := randomItem(r, lastNames)

	fullName := fmt.Sprintf(
		"%s %s",
		firstName,
		lastName,
	)

	region := randomRegion(r)

	// Generate age between 18 and 80 years.
	dateOfBirth := randomBirthDate(r, 18, 80, now)

	nik := generateNIK(
		r,
		region,
		dateOfBirth,
		gender,
	)

	return KTPData{
		NIK:           nik,
		Name:          fullName,
		PlaceOfBirth:  region.CityName,
		DateOfBirth:   dateOfBirth.Format("02-01-2006"),
		Gender:        gender,
		BloodType:     randomItem(r, bloodTypes),

		Address: fmt.Sprintf(
			"%s No.%d",
			randomItem(r, indonesianStreets),
			randInt(r, 1, 200),
		),

		RT_RW: fmt.Sprintf(
			"%02d/%02d",
			randInt(r, 1, 20),
			randInt(r, 1, 24),
		),

		Kel_Desa:      region.VillageName,
		Kecamatan:     region.DistrictName,
		Religion:      randomItem(r, religions),
		MaritalStatus: randomItem(r, maritalStatuses),
		Occupation:    randomItem(r, occupations),
		Citizenship:   "WNI",
		ValidUntil:    "Seumur Hidup",
	}
}

// GenerateKTPs generates numKTPs synthetic KTP records and saves them
// into ktp.csv.
func GenerateKTPs(numKTPs int) {
	if numKTPs <= 0 {
		fmt.Println("[!] Number of KTPs must be greater than 0")
		return
	}

	// Seed once per generation operation.
	seed := time.Now().UnixNano()
	r := rand.New(rand.NewSource(seed))

	file, err := os.Create("ktp.csv")
	if err != nil {
		fmt.Println("[!] Unable to create file:", err)
		return
	}
	defer func() {
		if err := file.Close(); err != nil {
			fmt.Println("[!] Unable to close file:", err)
		}
	}()

	writer := csv.NewWriter(file)

	header := []string{
		"NIK",
		"Nama",
		"Tempat Lahir",
		"Tanggal Lahir",
		"Jenis Kelamin",
		"Gol. Darah",
		"Alamat",
		"RT/RW",
		"Kel/Desa",
		"Kecamatan",
		"Agama",
		"Status Perkawinan",
		"Pekerjaan",
		"Kewarganegaraan",
		"Berlaku Hingga",
	}

	if err := writer.Write(header); err != nil {
		fmt.Println("[!] Unable to write CSV header:", err)
		return
	}

	now := time.Now()

	for i := 0; i < numKTPs; i++ {
		ktpData := generateRandomKTPData(r, now)

		record := []string{
			ktpData.NIK,
			ktpData.Name,
			ktpData.PlaceOfBirth,
			ktpData.DateOfBirth,
			ktpData.Gender,
			ktpData.BloodType,
			ktpData.Address,
			ktpData.RT_RW,
			ktpData.Kel_Desa,
			ktpData.Kecamatan,
			ktpData.Religion,
			ktpData.MaritalStatus,
			ktpData.Occupation,
			ktpData.Citizenship,
			ktpData.ValidUntil,
		}

		if err := writer.Write(record); err != nil {
			fmt.Printf(
				"[!] Unable to write record %d: %v\n",
				i+1,
				err,
			)
			return
		}
	}

	// Make sure buffered CSV data is written.
	writer.Flush()

	if err := writer.Error(); err != nil {
		fmt.Println("[!] CSV writer error:", err)
		return
	}

	fmt.Printf(
		"[*] Generated %d synthetic KTP entries and saved to ktp.csv\n",
		numKTPs,
	)
}
