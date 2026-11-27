/*
Copyright © 2025 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"fmt"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/konozz/chl/config"
	"github.com/konozz/chl/feishu"

	"github.com/spf13/cobra"
)

// itemResultCmd represents the item-result command
var itemResultCmd = &cobra.Command{
	Use:   "item-result",
	Short: "Check item purchase result from shop.48.cn",
	Long: `Check item purchase result by searching order history on shop.48.cn.
This command will search for orders containing the specified item_id to determine
if the purchase was successful.`,
	Run: func(cmd *cobra.Command, args []string) {
		res, err := feishu.Api.ReadRangeData(config.Conf.Reserved.TableToken, config.Conf.Reserved.SheetID, "")
		if err != nil {
			cmd.PrintErrf("Error retrieving data: %v\n", err)
			return
		}
		if len(res.ValueRange.Data) == 0 {
			cmd.Println("No data found in the specified range.")
			return
		}
		cmd.Println("Checking item purchase results...")

		cookieColIdx, itemIdColIdx, resultColIdx := -1, -1, -1
		for i, cell := range res.ValueRange.Data[0] {
			if cell == config.AliasValue(config.AliasCookie) {
				cookieColIdx = i
			} else if cell == config.AliasValue(config.AliasItemID) {
				itemIdColIdx = i
			} else if cell == config.AliasValue(config.AliasResult) {
				resultColIdx = i
			}
		}
		if cookieColIdx == -1 || itemIdColIdx == -1 || resultColIdx == -1 {
			cmd.Println("Required columns (Cookie, ItemID, Result) not found in the data.")
			return
		}

		for i, row := range res.ValueRange.Data {
			if i == 0 {
				continue // Skip header row
			}
			result := "Error"
			cookie := row[cookieColIdx]
			itemId := row[itemIdColIdx]

			if strings.TrimSpace(cookie) == "" || strings.TrimSpace(itemId) == "" {
				cmd.Printf("Row %d: Missing cookie or item_id. Skipping.\n", i)
				continue
			}

			// Check item purchase result
			hasOrder, err := checkItemPurchaseResult(cookie, itemId)
			if err != nil {
				cmd.Printf("Row %d: Error checking result for item_id '%s': %v\n", i, itemId, err)
			} else {
				if hasOrder {
					result = "Success"
				} else {
					result = "Failed"
				}
				cmd.Printf("Row %d: Item '%s' purchase result: %s\n", i, itemId, result)
			}

			// Write result back to sheet
			if err := feishu.Api.WriteCellData(config.Conf.Reserved.TableToken, config.Conf.Reserved.SheetID, feishu.Index2Range(i, resultColIdx), result); err != nil {
				cmd.Printf("Row %d: Error writing result '%s' to cell [%d, %d]: %v\n", i, result, i, resultColIdx, err)
			}
		}
	},
}

// checkItemPurchaseResult checks if there's an order containing the specified item_id
func checkItemPurchaseResult(cookie string, itemID string) (bool, error) {
	// Create a new HTTP client with cookie jar
	jar, err := cookiejar.New(nil)
	if err != nil {
		return false, fmt.Errorf("failed to create cookie jar: %w", err)
	}

	client := &http.Client{
		Jar:     jar,
		Timeout: 30 * time.Second,
	}

	// Parse cookie string and add to jar
	cookiePairs := strings.Split(cookie, ";")
	for _, pair := range cookiePairs {
		if strings.TrimSpace(pair) == "" {
			continue
		}
		parts := strings.SplitN(strings.TrimSpace(pair), "=", 2)
		if len(parts) == 2 {
			client.Jar.SetCookies(&url.URL{Scheme: "https", Host: "shop.48.cn"}, []*http.Cookie{
				{
					Name:   parts[0],
					Value:  parts[1],
					Domain: ".48.cn",
				},
			})
		}
	}

	// Access order history page
	orderURL := fmt.Sprintf("https://shop.48.cn/Order?order_status=-1&d=7")
	req, err := http.NewRequest("GET", orderURL, nil)
	if err != nil {
		return false, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/91.0.4472.124 Safari/537.36")

	resp, err := client.Do(req)
	if err != nil {
		return false, fmt.Errorf("failed to access order page: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return false, fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	// Read response body
	body := make([]byte, 1024*1024) // 1MB buffer
	n, err := resp.Body.Read(body)
	if err != nil && err.Error() != "EOF" {
		return false, fmt.Errorf("failed to read response body: %w", err)
	}
	bodyStr := string(body[:n])

	// Search for links containing the item_id
	// Pattern: /goods/Item/{item_id}
	pattern := fmt.Sprintf(`/goods/Item/%s`, regexp.QuoteMeta(itemID))
	matched, err := regexp.MatchString(pattern, bodyStr)
	if err != nil {
		return false, fmt.Errorf("failed to match pattern: %w", err)
	}

	return matched, nil
}

func init() {
	dataCmd.AddCommand(itemResultCmd)

	// Here you will define your flags and configuration settings.

	// Cobra supports Persistent Flags which will work for this command
	// and all subcommands, e.g.:
	// itemResultCmd.PersistentFlags().String("foo", "", "A help for foo")

	// Cobra supports local flags which will only run when this command
	// is called directly, e.g.:
	// itemResultCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
}
