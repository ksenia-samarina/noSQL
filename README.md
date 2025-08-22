# noSQL

## Компоненты системы:

### Catalog

Сервис, который хранит документы о собаках. Формат документа:

| Name       | KennelBreeder | KennelOwner | Color | Sex    | DateBirth  | Pedigree | Tattoo | Chip        | City            | Siblings | Height | Weight | FatherId | MotherId |
|------------|---------------|-------------|-------|--------|------------|----------|--------|-------------|-----------------|----------|--------|--------|----------|----------|
| Dog_133987 | Breeder_375   | Owner_142   | white | female | 2017-08-18 | 88       | T37195 | C0276066059 | Velika Novgorod | 237,50   | 98     | 15     | 15       | 32       |

Данные сохраняются в MongoDB.

#### Описание API:

- **AddDog**: позволяет добавить собаку в базу данных
- **AddDogsStatistics**: экспортирует срез данных о собаках в сервис Analytics
- **ExportCsv**: экспортирует данные из MongoDB батчами в csv файл
- **ExportToCatalog**: записывает данные о собаках из csv в MongoDB
- **ExportToPedigree**: экспортирует срез данных о собаках в сервис Pedigree
- **GenerateCsv**: генерирует случайные данные о собаках
- **GetDog**: по имени собаки позволяет достать соответствующие собаке данные из MongoDB

### Pedigree

Сервис, сохраняющий информацию о родстве собак в Neo4j.

#### Описание API:

- **AddDogPedigree**: добавляет новую собаку в граф
- **AddDogsPedigrees**: добавляет батч новых собак в граф
- **AddDogsPedigreesCsv**: экспортирует данные из csv файла батчами
- **GetDogPedigree**: позволяет вывести родословную собаки (глубина дерева - 3)

Пример запроса для `AddDogPedigreesCsv`:

```json
{
"batchSize": "10000",
"fileDogPath": "dogs.csv",
"fileRelPath": "relations.csv"
}
```

### Analytics

Сервис, считающий статистики по датасету собак в Clickhouse.

(не забыть накатить миграции)

- **AddDogsStatistics**: добавляет
- **GetAvgDogAge**: считает средний возраст собаки в базе
- **GetAvgDogHeight**: считает средний рост собаки в базе
- **GetAvgDogWeight**: считает средний вес собаки в базе
