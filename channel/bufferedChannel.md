# Downloading Product Images from an E-Commerce API

## Scenario

You work for an e-commerce company that manages 10.000+ product images stored on a remote server (e.g. Shopify, WooCommerce, or a custom CMS)

PM wants you to build a tool that:

- Download all product images for backup
- Does not exceed the API's rate limit of 2 requst per second
- Stops the entire operation after 5 seconds if something goes wrong (e.g. slow network, stuck server)
- Uses parallel workers to make downloading faster, but won't overload with many simultaneous requests.

## Why is the code important in this context?

Worker Pool -> helps with simultaneous download so it can go faster while making sure the concurrency is controlled

Channel -> Coordinate the workers while helping them accessing jobs and sending results.

Rate Limiter -> Limits the requests so we don't get 429 Too Many Requests or ban from the other API

Context Timeout -> Safe cancellation if a download hangs or too many requests.

## Code Implementation

Worker Pool of 3 workers -> Download 3 images at a time

Job/result Channels -> Clean communication and logging of which images succeded or failed

Rate Limiter of 2 per sec -> Prevents breaking API rules

Context with 5 sec timeout -> Stop safely if the API responds slowly
