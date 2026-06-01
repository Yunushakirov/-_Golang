package repository

import (
	"serials-mir/internal/models"
	"strings"
	"sync"
)

type Storage struct {
	mu      sync.RWMutex
	Content []models.Content
}

func NewStorage() *Storage {
	s := &Storage{}
	// База данных с реальными постерами (Kinopoisk CDN)
	s.Content = []models.Content{
		{
			ID: "1", Title: "Игра престолов", Category: "Сериалы", Rating: "9.0", Year: "2011-2019",
			ImageURL:    "https://avatars.mds.yandex.net/get-kinopoisk-image/1777765/dd78edfd-6a1f-486c-9a86-6cb8f1f116e5/600x900",
			HeroImage:   "https://avatars.mds.yandex.net/get-kinopoisk-image/10812607/689b0a70-7dc5-46f3-bc42-3ea15ea1d07d/orig",
			Description: "К вымышленному континенту Вестерос приближается зима. Семь могущественных семейств ведут смертельную борьбу за Железный трон.",
		},
		{
			ID: "2", Title: "Ход королевы", Category: "Сериалы", Rating: "8.5", Year: "2020",
			ImageURL:    "https://avatars.mds.yandex.net/get-kinopoisk-image/4303601/cc33630d-2101-44dc-bd05-fb3bbce24a49/600x900",
			Description: "Штат Кентукки, 1957 год. После смерти матери девятилетняя Элизабет Хармон остается в сиротском приюте, где открывает в себе невероятный талант к шахматам.",
		},
		{
			ID: "3", Title: "Волк с Уолл-стрит", Category: "Фильмы", Rating: "8.7", Year: "2013",
			ImageURL:    "https://avatars.mds.yandex.net/get-kinopoisk-image/1600647/430042eb-ee69-4818-aed0-a312400a26bf/600x900",
			Description: "1987 год. Джордан Белфорт становится брокером в успешном инвестиционном банке и вскоре открывает свою фирму, погружаясь в мир роскоши.",
		},
		{
			ID: "4", Title: "Оппенгеймер", Category: "Фильмы", Rating: "8.9", Year: "2023",
			ImageURL:    "https://avatars.mds.yandex.net/get-kinopoisk-image/4716873/893bba73-3105-4944-8d18-a38f929f2759/600x900",
			Description: "История жизни американского физика-теоретика Роберта Оппенгеймера, который во времена Второй мировой войны руководил Манхэттенским проектом.",
		},
		{
			ID: "5", Title: "Время приключений", Category: "Мультфильмы", Rating: "8.6", Year: "2010-2018",
			ImageURL:    "https://avatars.mds.yandex.net/get-kinopoisk-image/1600647/8444a5e3-4f10-4493-ad4e-761ab08dd2b3/600x900",
			Description: "Приключения мальчика Финна и его друга — волшебной собаки Джейка в постапокалиптическом мире Земли Ууу.",
		},
		{
			ID: "6", Title: "Истребитель демонов", Category: "Аниме", Rating: "8.8", Year: "2019",
			ImageURL:    "https://avatars.mds.yandex.net/get-kinopoisk-image/10812607/a115270b-5380-4441-9fe4-43497d7d19a7/600x900",
			Description: "Эпоха Тайсё. Тандзиро Камадо — старший сын в семье, который берет на себя заботу о родных после смерти отца, но однажды сталкивается с демонами.",
		},
		{
			ID: "7", Title: "Джентльмены", Category: "Фильмы", Rating: "8.5", Year: "2019",
			ImageURL:    "https://avatars.mds.yandex.net/get-kinopoisk-image/1600647/a419d20d-4ae6-4c7c-8b10-a9cb62118320/600x900",
			Description: "Талантливый выпускник Оксфорда, применив свой уникальный ум и невиданную дерзость, придумал нелегальную схему обогащения с использованием поместий обедневшей английской аристократии.",
		},
		{
			ID: "8", Title: "Гравити Фолз", Category: "Мультфильмы", Rating: "9.0", Year: "2012-2016",
			ImageURL:    "https://avatars.mds.yandex.net/get-kinopoisk-image/10812607/55db8ae1-7893-41bb-92cc-4eb1c469b81b/600x900",
			Description: "История рассказывает о приключениях близнецов, брата и сестры Диппера и Мэйбл Пайнс, чьи летние планы отправляются в чулан, когда родители оправляют их к дальнему родственнику в тихий городок.",
		},
	}
	return s
}

func (s *Storage) GetContent(category, searchQuery string) []models.Content {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var result []models.Content
	for _, item := range s.Content {
		matchCategory := category == "" || item.Category == category
		matchSearch := searchQuery == "" || strings.Contains(strings.ToLower(item.Title), strings.ToLower(searchQuery))
		if matchCategory && matchSearch {
			result = append(result, item)
		}
	}
	return result
}
