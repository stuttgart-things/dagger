_name = option("name") or "nginx"
_namespace = option("namespace") or "default"
_image = option("image") or "nginx:1.21"
_port = int(option("port") or "80")
_replicas = int(option("replicas") or "2")

_deployment = {
    apiVersion = "apps/v1"
    kind = "Deployment"
    metadata = {
        name = _name
        namespace = _namespace
        labels = {
            app = _name
        }
    }
    spec = {
        replicas = _replicas
        selector.matchLabels = {
            app = _name
        }
        template = {
            metadata.labels = {
                app = _name
            }
            spec.containers = [
                {
                    name = _name
                    image = _image
                    ports = [
                        {
                            containerPort = _port
                        }
                    ]
                }
            ]
        }
    }
}

_service = {
    apiVersion = "v1"
    kind = "Service"
    metadata = {
        name = _name
        namespace = _namespace
        labels = {
            app = _name
        }
    }
    spec = {
        selector = {
            app = _name
        }
        ports = [
            {
                port = _port
                targetPort = _port
                protocol = "TCP"
            }
        ]
        type = "ClusterIP"
    }
}

items = [_deployment, _service]
