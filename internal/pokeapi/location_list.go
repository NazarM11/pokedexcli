package pokeapi

import (
    "encoding/json"
    "fmt"
    "io"
)

func (c Client) ListLocations(pageURL *string) (RespShallowLocations, error) {
    url := "https://pokeapi.co/api/v2/location-area/"
    if pageURL != nil {
        url = *pageURL
    }
    var locations RespShallowLocations
    val, ok := c.cache.Get(url)
    if ok {
        err := json.Unmarshal(val, &locations)
        if err != nil {
            return RespShallowLocations{}, fmt.Errorf("Data error")
        }
        return locations, nil
    }
    res, err := c.httpClient.Get(url)
    if err != nil {
        return RespShallowLocations{}, fmt.Errorf("Url error")
    }
    defer res.Body.Close()
    
    body, err := io.ReadAll(res.Body)
    if err != nil {
		return RespShallowLocations{}, fmt.Errorf("Reading Error")
	}
    
    c.cache.Add(url, body)
    
    err = json.Unmarshal(body, &locations)
    if err != nil {
        return RespShallowLocations{}, fmt.Errorf("Data error")
    }
    return locations, nil
}