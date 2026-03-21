package pokeapi

import (
    "encoding/json"
    "fmt"
    "io"
)

func (c *Client) LocationAreaGet (locationName string) (LocationArea, error) {
	if locationName == "" {
		return LocationArea{}, fmt.Errorf("empty name")
	}
	url := "https://pokeapi.co/api/v2/location-area/" + locationName + "/"
	
	var location_data LocationArea
	
	val, ok := c.cache.Get(url)
	if ok {
        err := json.Unmarshal(val, &location_data)
        if err != nil {
            return LocationArea{}, fmt.Errorf("Data error")
        }
        return location_data, nil
	}
	
	res, err := c.httpClient.Get(url)
    if err != nil {
        return LocationArea{}, fmt.Errorf("Url error")
    }
    defer res.Body.Close()
    
    body, err := io.ReadAll(res.Body)
	if err != nil {
		return LocationArea{}, fmt.Errorf("Reading Error")
	}
    
    c.cache.Add(url, body)
    
    err = json.Unmarshal(body, &location_data)
    if err != nil {
        return LocationArea{}, fmt.Errorf("Data error")
    }
    return location_data, nil
}