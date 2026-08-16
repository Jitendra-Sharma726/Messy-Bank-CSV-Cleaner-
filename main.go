package main

import (
  "encoding/csv"
  "encoding/json"
  "fmt"
  "os"
  "strconv"
  "strings"
  "time"
)

// === DATA MODELS ===

// Transcation represents a clean, JSON-ready bank record.
type Transcation struct {
  Date string  'json:"date"`
  Description string 'json:"description"`
  category    string `json:"category"`
  Amount      float64 `json:"amount"`
}

// PipelineStats tracks processing metrics for the final report.
type PipelineStats struct {
  Totalrows   int
  Cleaned     int
  Skipped     int
  TotalIncome  float64
  TotalExpense float64

// === HELPER FUNCTIONS ===

// parseAmount strips whitespace, currency symbols, and commas, then converts to float64.
  func parseAmount(raw string) (float64, error) {
    cleaned := strings.TrimSpace(raw)
    cleaned = strings.ReplaceAll(cleaned, "$", "")
    cleaned = strings.ReplaceAll(cleaned, ",", "")
    return strconv.ParseFloat(cleaned, 64)


// parseDate converts MM/DD/YYYY to the standard YYYY-MM-DD.
  func parseDate(raw string) (string, error) {
    cleaned := strings.TrimSpace(raw)
    // Go uses Mon Jan 2 15:04:05 MST 2006 as its reference format date
    parsed, err := time.Parse("01/02/2006", cleaned)
    if err!= nil {
      return   "", err
      }
    return parsed.Format("2006-01-02"), nil
  }

    

  // === MAIN PIPELINE ===

  func main(){
    fmt.Println("=== Starting Data Pipeline ===")
    fmt.Println()


    //1. Open the CSV file
    file,err := os.Open("transcations.csv")
    if err != nil {
      fmt.Println("Error: Could not open transactions.csv")
      return
    }

    // Guarantee file closes when main() exits
    defer file.close()

    //2. Read all rows
    reader := csv.NewReader(file)

    //Prevent crashes on corrupted rows 
    reader.FieldsPerRecord = -1

    rows, err := reader.ReadAll()
    if err != nil {
       fmt.Println("Error reading CSV:", err)
      return
    }


    //3. Process the data
    var cleanLedger []Transaction
    stats := PipelineStats{
      //Exclude header row
      TotalRows: len(rows) - 1,
    }


   // skip header (index 0)
  for i := 1; i<len(rows); i++ {
    row := rows[i]
    rowNum := i + 1

  // Enforce excatly 4 columns
  if len(row) != 4 {
    fmt.Printf(" [SKIP] Row %d: expected 4 columns, found %d\n", rowNum, len(row))
    stats.Skipped++
    continue
  }

 // clean and standardize text fields
  cleanDesc := strings.ToUpper(strings.TrimSpace(row[1]))
  cleanCat  := strings.ToLower(strings.TrimSpace(row[2]))

// Parse the amount (spaces handled safely inside helper)
  cleanAmount, err   := parseAmount(row[3])
  if err != nil {
    fmt.Printf("  [SKIP] Row %d: invalid amount format\n", rowNum)
    stats.Skipped++
    continue
  }

// Append clean record to ledger 
 cleanLedger = append(cleanLedger, Transaction{
   Date:    cleanDate,
   Description: cleanDesc,
   Category:    cleanCat,
   Amount:      cleanAmount,
   })
   stats.Cleaned++
    

// Categorize income vs expense
 if cleanAmount >= 0 {
   stats.TotalIncome += cleanAmount
} else {
   stats.TotalExpense += cleanAmount
   }
}


//4. Export to JSON
outfile, err := os.Create("output.json")
if err != nil {
  fmt.Println("Error creating output.json:", err)
  return
}
defer outFile.Close()
    
encoder := json.NewEncoder(outFile)
encoder.SetIndent("", " ")

if err := encoder.Encode(cleanLedger); err != nil {
  fmt.Println("Error writing JSON:", err)
  return
}

    
//5. Print Summary Report (Do no modify below this line)
fmt.Println("=== Pipeline Complete ===")
fmt.Println()
fmt.Printf("   Rows processed        :   %d\n", stats.TotalRows)
fmt.Printf("   Sucessfully cleaned   :   %d\n", stats.Cleaned)
fmt.Printf("   Skipped (corrupted)   :   %d\n\n", stats.Skipped)
fmt.Printf("   Total Income          :   $%.2f\n", stats.TotalIncome)
fmt.Printf("   Total Expenses        :  -$%.2f\n", stats.TotalExpense*-1)
fmt.Printf("   Net Balance           :   $%.2f\n\n", stats.TotalIncome+stats.TotalExpense)
fmt.Println("  Output saved to: output.json")
    
}
    
    

    












    


    
    
    


    










    
    








    

    
    

    




   

    

    
    
    


    






    
    












    










    


    



    













    





    













  
