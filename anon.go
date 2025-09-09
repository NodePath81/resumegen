package main

import (
	"fmt"
	"math/rand"
	"strings"
	"time"
)

// anonymizeResume mutates the provided resume to mask personally identifiable
// information, keep experience entries but anonymize company names, and
// randomize project links.
func anonymizeResume(resume *Resume) {
	if resume == nil {
		return
	}

	// Seed RNG once per call for sufficient variability
	rand.Seed(time.Now().UnixNano())

	// Basic fake data pools
	fakeNames := []string{"张三", "李四", "王五", "赵六", "陈七"}
	fakeCities := []string{"北京", "上海", "广州", "深圳", "杭州"}

	// Name
	resume.Name = fakeNames[rand.Intn(len(fakeNames))]

	// Title retained but trimmed from company hints
	resume.Title = strings.TrimSpace(resume.Title)

	// Contact
	resume.Email = "anon" + randomDigits(4) + "@example.com"
	resume.Phone = randomMaskedPhone()
	resume.Website = "https://example.com"
	resume.Location = fakeCities[rand.Intn(len(fakeCities))]

	// Remove identifiable logo
	resume.Logo = ""
	resume.LogoMime = ""

	// Keep experience but anonymize company names
	for i := range resume.Experience {
		resume.Experience[i].Company = randomCompanyName()
		// Scrub dates
		resume.Experience[i].Start = randomYearMonth()
		resume.Experience[i].End = randomYearMonthOrPresent()
	}

	// Randomize links in projects to avoid leaking domains
	for i := range resume.Projects {
		resume.Projects[i].Link = generateFakeProjectURL()
		// Scrub dates
		resume.Projects[i].Start = randomYearMonth()
		resume.Projects[i].End = randomYearMonthOrPresent()
	}

	// Anonymize education entries and their dates
	for i := range resume.Education {
		resume.Education[i].School = randomSchoolName()
		resume.Education[i].Major = randomMajorName()
		resume.Education[i].Degree = randomDegreeName()
		resume.Education[i].Start = randomYear()
		resume.Education[i].End = randomYear()
	}
}

func randomDigits(n int) string {
	digits := make([]byte, n)
	for i := 0; i < n; i++ {
		digits[i] = byte('0' + rand.Intn(10))
	}
	return string(digits)
}

func randomMaskedPhone() string {
	// Mainland China style: 1[3-9]xxxxxxxxx, mask middle section
	prefixes := []string{"130", "131", "132", "133", "134", "135", "136", "137", "138", "139", "150", "151", "152", "155", "156", "157", "158", "159", "186", "187", "188", "189"}
	prefix := prefixes[rand.Intn(len(prefixes))]
	// last 4 visible digits
	last := randomDigits(4)
	return prefix + "****" + last
}

func randomAlphaNum(n int) string {
	const letters = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	b := make([]byte, n)
	for i := 0; i < n; i++ {
		b[i] = letters[rand.Intn(len(letters))]
	}
	return string(b)
}

func randomCompanyName() string {
	base := []string{"某互联网公司", "知名科技公司", "某大型企业", "创业公司", "科技公司A", "科技公司B", "创新科技"}
	suffix := []string{"有限公司", "集团", "股份有限公司", "科技"}
	return base[rand.Intn(len(base))] + suffix[rand.Intn(len(suffix))]
}

func generateFakeProjectURL() string {
	// Use example.com to avoid real domains
	return "https://example.com/p/" + strings.ToLower(randomAlphaNum(8))
}

func randomYear() string {
	y := 2012 + rand.Intn(13) // 2012-2024
	return fmt.Sprintf("%d", y)
}

func randomYearMonth() string {
	y := 2012 + rand.Intn(13)
	m := 1 + rand.Intn(12)
	return fmt.Sprintf("%04d-%02d", y, m)
}

func randomYearMonthOrPresent() string {
	if rand.Intn(3) == 0 {
		return "至今"
	}
	return randomYearMonth()
}

func randomSchoolName() string {
	schools := []string{"某大学"}
	return schools[rand.Intn(len(schools))]
}

func randomMajorName() string {
	majors := []string{"计算机科学", "软件工程", "信息工程", "电子与计算机"}
	return majors[rand.Intn(len(majors))]
}

func randomDegreeName() string {
	degrees := []string{"学士"}
	return degrees[rand.Intn(len(degrees))]
}
