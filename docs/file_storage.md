# Which module provides `file_storage`?

`file_storage` comes from this Go module, in the Collector **contrib** repo:

```
github.com/open-telemetry/opentelemetry-collector-contrib/extension/storage/filestorage v0.167.0
```

The module is called `filestorage`, but in `config.yaml` you write `file_storage`.

## What it does

It works like a bookmark. The filelog receiver reads log files, and
`file_storage` saves the place where it stopped. After a restart, the Collector
continues from that place and does not read everything again.

## How to use it

1. Add the module to the builder manifest (`collector/builder-config.yaml`).
   In this repo it is already there:

   ```yaml
   extensions:
     - gomod: github.com/open-telemetry/opentelemetry-collector-contrib/extension/storage/filestorage v0.167.0
   ```

2. Rebuild the Collector. The module and its dependencies must be in the offline
   module cache. A cache zip made before this module was added does not have them.

3. Turn it on in `config.yaml`. All three places are needed:

   ```yaml
   extensions:
     file_storage:                 # 1. define the extension
       directory: ./storage        #    folder for the saved positions
       create_directory: true      #    create the folder if it is missing

   receivers:
     filelog:
       include: [ ./logs/*.log ]
       start_at: beginning
       storage: file_storage       # 2. tell filelog to use it

   service:
     extensions: [file_storage]    # 3. start it with the Collector
   ```

   The full example is in [`collector/config.yaml`](../collector/config.yaml).

## How to check that it works

1. Start the Collector with one line in `logs/app.log`. It prints that line.
2. Stop it, add a second line to the file, and start it again.
3. It should print only the second line.
