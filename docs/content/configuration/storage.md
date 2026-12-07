---
title: Configuring Storage
description: Configuring Storage in Athens
weight: 3
---

## Storage

The Athens proxy supports many storage types:

- [Storage](#storage)
- [Memory](#memory)
      - [Configuration:](#configuration)
- [Disk](#disk)
      - [Configuration:](#configuration-1)
- [Mongo](#mongo)
      - [Configuration:](#configuration-2)
- [Google Cloud Storage](#google-cloud-storage)
      - [Configuration:](#configuration-3)
- [AWS S3](#aws-s3)
      - [Configuration:](#configuration-4)
- [Minio](#minio)
      - [Configuration:](#configuration-5)
    - [DigitalOcean Spaces](#digitalocean-spaces)
      - [Configuration:](#configuration-6)
    - [Alibaba OSS](#alibaba-oss)
      - [Configuration:](#configuration-7)
- [Azure Blob Storage](#azure-blob-storage)
      - [Configuration:](#configuration-8)
- [External Storage](#external-storage)
      - [Configuration:](#configuration-9)
- [Running multiple Athens pointed at the same storage](#running-multiple-athens-pointed-at-the-same-storage)
  - [Using etcd as the single flight mechanism](#using-etcd-as-the-single-flight-mechanism)
  - [Using redis as the single flight mechanism](#using-redis-as-the-single-flight-mechanism)
    - [Direct connection to redis](#direct-connection-to-redis)
    - [Connecting to redis via redis sentinel](#connecting-to-redis-via-redis-sentinel)

All of them can be configured using `config.toml` file. You need to set a valid driver in `StorageType` value or you can set it in environment variable `ATHENS_STORAGE_TYPE` on your server.
Also for most of the drivers you need to provide additional configuration data which will be described below.

## Memory

This storage doesn't need any specific configuration and it's also used by default in the Athens project. It writes all of data into local disk into `tmp` dir.

**This storage type should only be used for development purposes!**

##### Configuration:

    # StorageType sets the type of storage backend the proxy will use.
    # Env override: ATHENS_STORAGE_TYPE
    StorageType = "memory"

## Disk

Disk storage allows modules to be stored on a file system. The location on disk where modules will be stored can be configured.

>You can pre-fill disk-based storage to enable Athens deployments that have no access to the internet. See [here](/configuration/prefill-disk-cache) for instructions on how to do that.

##### Configuration:

    # StorageType sets the type of storage backend the proxy will use.
    # Env override: ATHENS_STORAGE_TYPE
    StorageType = "disk"

    [Storage]
        [Storage.Disk]
            RootPath = "/path/on/disk"

where `/path/on/disk` is your desired location. Also it can be set using `ATHENS_DISK_STORAGE_ROOT` env

## Mongo

This driver uses a [Mongo](https://www.mongodb.com/) server as data storage. On start this driver will create an `athens` database and `module` collection on your Mongo server.

##### Configuration:

    # StorageType sets the type of storage backend the proxy will use.
    # Env override: ATHENS_STORAGE_TYPE
    StorageType = "mongo"

    [Storage]
        [Storage.Mongo]
            # Full URL for mongo storage
            # Env override: ATHENS_MONGO_STORAGE_URL
            URL = "mongodb://127.0.0.1:27017"

            # Not required parameter
            # Path to certificate to use for the mongo connection
            # Env override: ATHENS_MONGO_CERT_PATH
            CertPath = "/path/to/cert/file"

            # Not required parameter
            # Allows for insecure SSL / http connections to mongo storage
            # Should be used for testing or development only
            # Env override: ATHENS_MONGO_INSECURE
            Insecure = false

            # Not required parameter
            # Allows for use of custom database 
            # Env override: ATHENS_MONGO_DEFAULT_DATABASE
            DefaultDBName = athens

            # Not required parameter
            # Allows for use of custom collection 
            # Env override: ATHENS_MONGO_DEFAULT_COLLECTION
            DefaultCollectionName = modules
## Google Cloud Storage

This driver uses [Google Cloud Storage](https://cloud.google.com/storage/) and assumes that you already have an `account` and `bucket` in it.
If you never used Google Cloud Storage there is [quick guide](https://cloud.google.com/storage/docs/creating-buckets#storage-create-bucket-console)
how to create `bucket` inside it.

##### Configuration:

    # StorageType sets the type of storage backend the proxy will use.
    # Env override: ATHENS_STORAGE_TYPE
    StorageType = "gcp"

    [Storage]
        [Storage.GCP]
            # ProjectID to use for GCP Storage
            # Env overide: GOOGLE_CLOUD_PROJECT
            ProjectID = "YOUR_GCP_PROJECT_ID"

            # Bucket to use for GCP Storage
            # Env override: ATHENS_STORAGE_GCP_BUCKET
            Bucket = "YOUR_GCP_BUCKET"

## AWS S3

This driver is using the [AWS S3](https://aws.amazon.com/s3/) and assumes that you already have `account` and `bucket` created in it.
If you never used Amazon Web Services there is [quick guide](https://docs.aws.amazon.com/AmazonS3/latest/gsg/GetStartedWithS3.html) how to create `bucket` inside it.
After this you can pass your credentials inside `config.toml` file.  If the access key ID and secret access key are not specified in `config.toml`, the driver will attempt to load credentials for the default profile from the [AWS CLI configuration file](https://docs.aws.amazon.com/cli/latest/userguide/cli-configure-files.html) created during installation.

##### Configuration:

    # StorageType sets the type of storage backend the proxy will use.
    # Env override: ATHENS_STORAGE_TYPE
    StorageType = "s3"
    
    [Storage]
            [Storage.S3]
            ### The authentication model is as below for S3 in the following order
            ### If AWS_CREDENTIALS_ENDPOINT is specified and it returns valid results, then it is used
            ### If config variables are specified and they are valid, then they return valid results, then it is used
            ### Otherwise, it will default to default configurations which is as follows
            # attempt to find credentials in the environment, in the shared
            # configuration (~/.aws/credentials) and from ec2 instance role
            # credentials. See
            # https://godoc.org/github.com/aws/aws-sdk-go#hdr-Configuring_Credentials
            # and
            # https://godoc.org/github.com/aws/aws-sdk-go/aws/session#hdr-Environment_Variables
            # for environment variables that will affect the aws configuration.
            # Setting UseDefaultConfiguration would only use default configuration. It will be deprecated in future releases 
            # and is recommended not to use it.

            # Region for S3 storage
            # Env override: AWS_REGION
            Region = "MY_AWS_REGION"

            # Access Key for S3 storage
            # Env override: AWS_ACCESS_KEY_ID
            Key = "MY_AWS_ACCESS_KEY_ID"

            # Secret Key for S3 storage
            # Env override: AWS_SECRET_ACCESS_KEY
            Secret = "MY_AWS_SECRET_ACCESS_KEY"
    
            # Session Token for S3 storage
            # Not required parameter
            # Env override: AWS_SESSION_TOKEN
            Token = ""

            # S3 Bucket to use for storage
            # Env override: ATHENS_S3_BUCKET_NAME
            Bucket = "MY_S3_BUCKET_NAME"
            
            # Optional server-side encryption algorithm, for example "AES256" or "aws:kms".
            # Leave empty to use the bucket's default encryption without sending an SSE header.
            # Env override: ATHENS_S3_SERVER_SIDE_ENCRYPTION
            ServerSideEncryption = ""

            # Optional KMS key ID or ARN when using SSE-KMS.
            # Leave empty to let S3 choose the KMS key.
            # Env override: ATHENS_S3_SSE_KMS_KEY_ID
            SSEKMSKeyID = ""

            # Optional S3 Bucket Key setting for SSE-KMS ("aws:kms").
            # Leave unset to preserve the bucket default; false explicitly disables it.
            # Env override: ATHENS_S3_BUCKET_KEY_ENABLED
            # BucketKeyEnabled = true

            # If true then path style url for s3 endpoint will be used
            # Env override: AWS_FORCE_PATH_STYLE
            ForcePathStyle = false

            # If true then the default aws configuration will be used. This will
            # attempt to find credentials in the environment, in the shared
            # configuration (~/.aws/credentials) and from ec2 instance role
            # credentials. See
            # https://godoc.org/github.com/aws/aws-sdk-go#hdr-Configuring_Credentials
            # and
            # https://godoc.org/github.com/aws/aws-sdk-go/aws/session#hdr-Environment_Variables
            # for environment variables that will affect the aws configuration.
            # Env override: AWS_USE_DEFAULT_CONFIGURATION
            UseDefaultConfiguration = false

            # https://docs.aws.amazon.com/sdk-for-go/api/aws/credentials/endpointcreds/
            # Note that this the URI should not end with / when AwsContainerCredentialsRelativeURI is set
            # Env override: AWS_CREDENTIALS_ENDPOINT
            CredentialsEndpoint = ""

            # Env override: AWS_CONTAINER_CREDENTIALS_RELATIVE_URI
            # If you are planning to use AWS Fargate, please use http://169.254.170.2 for CredentialsEndpoint
            # Ref: https://docs.aws.amazon.com/AmazonECS/latest/developerguide/task-metadata-endpoint-v2.html
            AwsContainerCredentialsRelativeURI = ""

            # An optional endpoint URL (hostname only or fully qualified URI)
            # that overrides the default generated endpoint for S3 storage client.
            #
            # You must still provide a `Region` value when specifying an endpoint.
            # Env override: AWS_ENDPOINT
            Endpoint = ""

            # Optional CDN or custom-domain base URL (for example an R2 Custom Domain
            # or CloudFront distribution) used for unsigned GETs of module artifacts.
            # Athens falls back to the S3 API on CDN misses and errors. Existence
            # checks, uploads, listings, deletes, and storage verification use S3.
            # Env override: ATHENS_S3_CDN_ENDPOINT
            CDNEndpoint = ""

            # Optional Cache-Control metadata header set on uploaded module objects
            # (.info, .mod, .zip), for example "public, max-age=31536000, immutable".
            # Leave empty to omit the Cache-Control header on upload.
            # Env override: ATHENS_S3_CACHE_CONTROL
            CacheControl = ""

### Explicit server-side encryption headers

Buckets can require encryption headers on each upload, even when default encryption
is already configured on the bucket. Set `ServerSideEncryption` to `"AES256"` for
SSE-S3 or `"aws:kms"` for SSE-KMS. For SSE-KMS, `SSEKMSKeyID` optionally selects a
KMS key ID or ARN; omit it to use the AWS-managed S3 key. AWS validates encryption
algorithms and key settings.

For example, configure SSE-KMS through environment variables:

```console
ATHENS_S3_SERVER_SIDE_ENCRYPTION=aws:kms
ATHENS_S3_SSE_KMS_KEY_ID=arn:aws:kms:us-east-1:123456789012:key/your-key-id
```

`BucketKeyEnabled` (environment variable `ATHENS_S3_BUCKET_KEY_ENABLED`) optionally
controls S3 Bucket Keys for SSE-KMS. Leaving it unset preserves the bucket default;
setting it to `false` explicitly disables the bucket key for uploaded objects.

These settings apply to `.info`, `.mod`, and `.zip` uploads, including multipart
uploads. Leaving all three settings unset preserves the existing behavior: Athens
sends no encryption headers and relies on the bucket's encryption configuration.
No bucket or KMS key is created or modified by these settings. The uploading
identity must have permission to use the selected KMS key; see the
[AWS SSE-KMS documentation](https://docs.aws.amazon.com/AmazonS3/latest/userguide/UsingKMSEncryption.html).

### CDN or custom-domain read endpoint and object Cache-Control

Set `CDNEndpoint` (environment variable `ATHENS_S3_CDN_ENDPOINT`) to the base URL
of a CDN or custom domain serving the bucket, such as a Cloudflare R2 custom
domain or a CloudFront distribution. Athens tries an unsigned GET there for
each `.info`, `.mod`, and `.zip` read. A successful CDN read saves a signed S3
request. Athens tries the signed S3 endpoint if it cannot get a successful
CDN response, including a cached `404` or `403`. It waits up to five seconds
for CDN response headers, or less if `Timeout` is shorter. Once a successful
response starts streaming, a read error interrupts that transfer. While the
CDN is unavailable or caches a miss, the extra request can add latency and
S3 traffic. Existence checks, uploads, listings, deletes, and `-verify-storage`
use the S3 API directly.

Set `CacheControl` (environment variable `ATHENS_S3_CACHE_CONTROL`) to attach
`Cache-Control` metadata to new `.info`, `.mod`, and `.zip` uploads, including
multipart uploads. Existing objects keep their metadata. Use a long lifetime
such as `public, max-age=31536000, immutable` only for public artifacts that you
can treat as immutable.

- A public custom domain can serve artifacts directly to anyone with the
  object URL, outside Athens' authentication. For private artifacts, use a
  read endpoint restricted to Athens or leave `CDNEndpoint` empty.
  See [R2 public buckets](https://developers.cloudflare.com/r2/buckets/public-buckets/).
- Cache eligibility and expiration depend on the CDN's rules. Cloudflare
  includes `.zip` in its default cacheable extensions. Add a cache rule for
  `.info` and `.mod` if you want to cache them too.
  See [Cloudflare's default cache behavior](https://developers.cloudflare.com/cache/concepts/default-cache-behavior/#default-cached-file-extensions).
- A cached artifact can remain visible after a deletion or replacement in S3.
  This includes versions removed by `-verify-storage -purge`. Invalidate the
  affected URLs when a deletion or repair needs to take effect immediately.
  Keep the error cache TTL short to limit the time Athens falls back to S3
  after an object becomes available.
  See [R2 cache consistency](https://developers.cloudflare.com/r2/reference/consistency/#caching)
  and [CloudFront error caching](https://docs.aws.amazon.com/AmazonCloudFront/latest/DeveloperGuide/custom-error-pages-expiration.html).

## Minio

[Minio](https://www.minio.io/) is an open source object storage server that provides an interface for S3 compatible block storages. If you have never used minio, you can read this [quick start guide](https://docs.minio.io/).  Any S3 compatible object storage is supported by Athens through the minio interface. Below, you can find different configuration options we provide for Minio. Example configuration for Digital Ocean and Alibaba OSS block storages are provided below.

##### Configuration:

    # StorageType sets the type of storage backend the proxy will use.
    # Env override: ATHENS_STORAGE_TYPE
    StorageType = "minio"

    [Storage]
        [Storage.Minio]
            # Endpoint for Minio storage
            # Env override: ATHENS_MINIO_ENDPOINT
            Endpoint = "127.0.0.1:9001"

            # Access Key for Minio storage
            # Env override: ATHENS_MINIO_ACCESS_KEY_ID
            Key = "YOUR_MINIO_SECRET_KEY"

            # Secret Key for Minio storage
            # Env override: ATHENS_MINIO_SECRET_ACCESS_KEY
            Secret = "YOUR_MINIO_SECRET_KEY"

            # Enable SSL for Minio connections
            # Defaults to true
            # Env override: ATHENS_MINIO_USE_SSL
            EnableSSL = false

            # Minio Bucket to use for storage
            # Env override: ATHENS_MINIO_BUCKET_NAME
            Bucket = "gomods"

#### DigitalOcean Spaces

For Athens to communicate with [DigitalOcean Spaces](https://www.digitalocean.com/products/spaces/), we are using Minio driver because DO Spaces tries to be [fully compatible with it](https://developers.digitalocean.com/documentation/spaces/).
Also configuration for this storage looks almost the same in our proxy as for [Minio](#minio).

##### Configuration:

    # StorageType sets the type of storage backend the proxy will use.
    # Env override: ATHENS_STORAGE_TYPE
    StorageType = "minio"

    [Storage]
        [Storage.Minio]
            # Address of DO Spaces storage
            # Env override: ATHENS_MINIO_ENDPOINT
            Endpoint = "YOUR_ADDRESS.digitaloceanspaces.com"

            # Access Key for DO Spaces storage
            # Env override: ATHENS_MINIO_ACCESS_KEY_ID
            Key = "YOUR_DO_SPACE_KEY_ID"

            # Secret Key for DO Spaces storage
            # Env override: ATHENS_MINIO_SECRET_ACCESS_KEY
            Secret = "YOUR_DO_SPACE_SECRET_KEY"

            # Enable SSL
            # Env override: ATHENS_MINIO_USE_SSL
            EnableSSL = true

            # Space name in your DO Spaces storage
            # Env override: ATHENS_MINIO_BUCKET_NAME
            Bucket = "YOUR_DO_SPACE_NAME"

            # Region for DO Spaces storage
            # Env override: ATHENS_MINIO_REGION
            Region = "YOUR_DO_SPACE_REGION"

#### Alibaba OSS

For Athens to communicate with [Alibaba Cloud Object Storage Service](https://www.alibabacloud.com/product/oss), we are using Minio driver.
Also configuration for this storage looks almost the same in our proxy as for [Minio](#minio).

##### Configuration:

    # StorageType sets the type of storage backend the proxy will use.
    # Env override: ATHENS_STORAGE_TYPE
    StorageType = "minio"

    [Storage]
        [Storage.Minio]
            # Address of Alibaba OSS storage
            # Env override: ATHENS_MINIO_ENDPOINT
            Endpoint = "YOUR_ADDRESS.aliyuncs.com"

            # Access Key for Minio storage
            # Env override: ATHENS_MINIO_ACCESS_KEY_ID
            Key = "YOUR_OSS_KEY_ID"

            # Secret Key for Alibaba OSS storage
            # Env override: ATHENS_MINIO_SECRET_ACCESS_KEY
            Secret = "YOUR_OSS_SECRET_KEY"

            # Enable SSL
            # Env override: ATHENS_MINIO_USE_SSL
            EnableSSL = true

            # Parent folder in your Alibaba OSS storage
            # Env override: ATHENS_MINIO_BUCKET_NAME
            Bucket = "YOUR_OSS_FOLDER_PREFIX"

## Azure Blob Storage

This driver uses [Azure Blob Storage](https://azure.microsoft.com/services/storage/blobs/) 

> If you never used Azure Blog Storage, here is a [quickstart](https://aka.ms/azureblob-quickstart)

It assumes that you already have the following:

- [An Azure storage account](https://docs.microsoft.com/azure/storage/common/storage-account-overview?toc=%2fazure%2fstorage%2fblobs%2ftoc.json)
- [The credentials (storage account key)](https://docs.microsoft.com/rest/api/storageservices/authorize-with-shared-key)  
- A container (to store blobs)


##### Configuration:

    # StorageType sets the type of storage backend the proxy will use.
    # Env override: ATHENS_STORAGE_TYPE
    StorageType = "azureblob"

    [Storage]
        [Storage.AzureBlob]
            # Storage Account name for Azure Blob
            # Env override: ATHENS_AZURE_ACCOUNT_NAME
            AccountName = "MY_AZURE_BLOB_ACCOUNT_NAME"

            # Account Key to use with the storage account
            # Env override: ATHENS_AZURE_ACCOUNT_KEY
            AccountKey = "MY_AZURE_BLOB_ACCOUNT_KEY"

            # Managed Identity Resource Id to use with the storage account
            # Env override: ATHENS_AZURE_MANAGED_IDENTITY_RESOURCE_ID
            ManagedIdentityResourceId = "MY_AZURE_MANAGED_IDENTITY_RESOURCE_ID"

            # Storage Resource to use with the storage account
            # Env override: ATHENS_AZURE_STORAGE_RESOURCE
            StorageResource = "MY_AZURE_STORAGE_RESOURCE"

            # Name of container in the blob storage
            # Env override: ATHENS_AZURE_CONTAINER_NAME
            ContainerName = "MY_AZURE_BLOB_CONTAINER_NAME"

## External Storage

External storage lets Athens connect to your own implementation of a storage backend. 
All you have to do is implement the [storage.Backend](https://github.com/gomods/athens/blob/main/pkg/storage/backend.go#L4) interface and run it behind an http server. 

Once you implement the backend server, you must then configure Athens to use that storage backend as such:

##### Configuration:
    # Env override: ATHENS_STORAGE_TYPE
    StorageType = "external"

    [Storage]
        [Storage.External]
            # Env override: ATHENS_EXTERNAL_STORAGE_URL
            URL = "http://localhost:9090"

Athens provides a convenience wrapper that lets you implement a storage backend with ease. See the following example: 


```golang
package main

import (
    "github.com/gomods/athens/pkg/storage"
    "github.com/gomods/athens/pkg/storage/external"
)

// TODO: implement storage.Backend
type myCustomStorage struct {
    storage.Backend
}

func main() {
    handler := external.NewServer(&myCustomStorage{})
    http.ListenAndServe(":9090", handler)
}
```

## Running multiple Athens pointed at the same storage

Athens has the ability to run concurrently pointed at the same storage medium, using
a distributed locking mechanism called "single flight".

By default, Athens is configured to use the `memory` single flight, which
stores locks in local memory. This works when running a single Athens instance, given
the process has access to it's own memory. However, when running multiple Athens instances
pointed at the same storage, a distributed locking mechansism is required.

Athens supports several distributed locking mechanisms:

- `etcd`
- `redis`
- `redis-sentinel`
- `gcp` (available when using the `gcp` storage type)
- `azureblob` (available when using the `azureblob` storage type)
- `s3` (available when using the `s3` storage type)

Setting the `SingleFlightType` (or `ATHENS_SINGLE_FLIGHT TYPE` in the environment) configuration
value will enable usage of one of the above mechanisms. The `azureblob`, `gcp` and `s3` types require
no extra configuration.

### Using etcd as the single flight mechanism

Using the `etcd` mechanism is very simple, just a comma separated list of etcd endpoints.
The recommend configuration is 3 endpoints, however, more can be used.
  
    SingleFlightType = "etcd"

    [SingleFlight]
        [SingleFlight.Etcd]
            # Env override: ATHENS_ETCD_ENDPOINTS
            Endpoints = "localhost:2379,localhost:22379,localhost:32379"

### Using redis as the single flight mechanism

Athens supports two mechanisms of communicating with redis: direct connection, and
connecting via redis sentinels.

#### Direct connection to redis

Using a direct connection to redis is simple, and only requires a single `redis-server`.
You can also optionally specify a password to connect to the redis server with

    SingleFlightType = "redis"

    [SingleFlight]
        [SingleFlight.Redis]
            # Endpoint is the redis endpoint for the single flight mechanism
            # Env override: ATHENS_REDIS_ENDPOINT
            Endpoint = "127.0.0.1:6379"

            # Password is the password for the redis instance
            # Env override: ATHENS_REDIS_PASSWORD
            Password = ""

Connecting to Redis via a [redis url](https://github.com/redis/redis-specifications/blob/master/uri/redis.txt) is also
supported:

    SingleFlightType = "redis"

    [SingleFlight]
        [SingleFlight.Redis]
            # Endpoint is the redis endpoint for the single flight mechanism
            # Env override: ATHENS_REDIS_ENDPOINT
            # Note, if TLS is required use rediss:// instead.
            Endpoint = "redis://user:password@127.0.0.1:6379/0?protocol=3"

If the redis url is invalid or cannot be parsed, Athens will fall back to treating `Endpoint` as if it were
a normal `host:port` pair. If a password is supplied in the redis url, in addition to being provided in the `Password`
configuration option, the two values must match otherwise Athens will fail to start.

##### Customizing lock configurations:
If you would like to customize the distributed lock options then you can optionally override the default lock config to better suit your use-case:

    [SingleFlight.Redis]
        ...
        [SingleFlight.Redis.LockConfig]
            # TTL for the lock in seconds. Defaults to 900 seconds (15 minutes).
            # Env override: ATHENS_REDIS_LOCK_TTL
            TTL = 900
            # Timeout for acquiring the lock in seconds. Defaults to 15 seconds.
            # Env override: ATHENS_REDIS_LOCK_TIMEOUT
            Timeout = 15
            # Max retries while acquiring the lock. Defaults to 10.
            # Env override: ATHENS_REDIS_LOCK_MAX_RETRIES
            MaxRetries = 10

Customizations may be required in some cases for eg, you can set a higher TTL if it usually takes longer than 5 mins to fetch the modules in your case.

#### Connecting to redis via redis sentinel

**NOTE**: redis-sentinel requires a working knowledge of redis and is not recommended for
everyone.

redis sentinel is a high-availability set up for redis, it provides automated monitoring, replication,
failover and configuration of multiple redis servers in a leader-follower setup. It is more
complex than running a single redis server and requires multiple disperate instances of redis
running distributed across nodes.

For more details on redis-sentinel, check out the [documentation](https://redis.io/topics/sentinel)

As redis-sentinel is a more complex set up of redis, it requires more configuration than standard redis.

Required configuration:

- `Endpoints` is a list of redis-sentinel endpoints to connect to, typically 3, but more can be used
- `MasterName` is the named master instance, as configured in the `redis-sentinel` [configuration](https://redis.io/topics/sentinel#configuring-sentinel)

Optionally, like `redis`, you can also specify a password to connect to the `redis-sentinel` endpoints with

    SingleFlightType = "redis-sentinel"

    [SingleFlight]
      [SingleFlight.RedisSentinel]
          # Endpoints is the redis sentinel endpoints to discover a redis
          # master for a SingleFlight lock.
          # Env override: ATHENS_REDIS_SENTINEL_ENDPOINTS
          Endpoints = ["127.0.0.1:26379"]
          # MasterName is the redis sentinel master name to use to discover
          # the master for a SingleFlight lock
          MasterName = "redis-1"
          # SentinelPassword is an optional password for authenticating with
          # redis sentinel
          SentinelPassword = "sekret"

          # DB is the redis database number to connect to
          # Env override: ATHENS_REDIS_SENTINEL_DB
          DB = 0

          # RedisUsername is the username for authenticating with the redis master
          # Env override: ATHENS_REDIS_USERNAME
          RedisUsername = ""

          # RedisPassword is the password for authenticating with the redis master
          # Env override: ATHENS_REDIS_PASSWORD
          RedisPassword = ""

Distributed lock options can be customised for redis sentinel as well, in a similar manner as described above for redis.


### Using GCP as a singleflight mechanism

The GCP singleflight mechanism does not required configuration, and works out of the box. It has a
single option with which it can be customized:

    [SingleFlight.GCP]
        # Threshold for how long to wait in seconds for an in-progress GCP upload to
        # be considered to have failed to unlock.
        StaleThreshold = 120

### Using S3 as a singleflight mechanism

The S3 singleflight mechanism works out of the box with the `s3` storage type and needs no
extra infrastructure. While a module version is being saved, Athens holds a small lock object
under the `lock/` prefix of the storage bucket. The lock is created with an S3 conditional
write (`If-None-Match: *`), so when several Athens instances race to fill the same module only
one of them fetches it from upstream; the others wait for the lock to be released and then
serve the stored module. The lock object is deleted once the save finishes. Lock writes
use the server-side encryption settings configured under `Storage.S3`, just like module uploads.

Conditional writes are supported by Amazon S3 and by recent releases of S3-compatible stores such
as MinIO. Verify that your store honours `If-None-Match` before enabling this mechanism, as a
store that ignores the header offers no protection.

    SingleFlightType = "s3"

    [SingleFlight.S3]
        # TTL in seconds after which a lock left behind by a crashed instance is
        # considered stale and reclaimed. Defaults to 900 seconds (15 minutes).
        # Env override: ATHENS_S3_LOCK_TTL
        TTL = 900
        # Timeout for acquiring the lock in seconds. Defaults to 15 seconds.
        # Env override: ATHENS_S3_LOCK_TIMEOUT
        Timeout = 15
        # Max retries while acquiring the lock. Defaults to 10.
        # Env override: ATHENS_S3_LOCK_MAX_RETRIES
        MaxRetries = 10

The `TTL` only matters when an Athens instance dies while holding a lock: the lock is reclaimed
once it is older than the TTL, so set it above the longest time a module save can take.

> If Athens served zips built by an old, buggy Go toolchain, see
> [Verifying stored modules]({{< ref "verify-storage" >}}) to detect and purge them.
