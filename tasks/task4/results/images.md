# Логи списков образов

## docker image ls

```
WARNING: This output is designed for human readability. For machine-readable output, please use --format.
IMAGE                                                                                                 ID             DISK USAGE   CONTENT SIZE   EXTRA
booking-service:latest                                                                                0f58e27d47e4        203MB         49.6MB        
booking-test:latest                                                                                   e8199f58447c        203MB         49.6MB        
docker:24                                                                                             9b17a9f25adf        480MB          127MB        
docker:24-dind                                                                                        9b17a9f25adf        480MB          127MB        
firecow/gitlab-ci-local-util:latest                                                                   1dc43cf4d8a4        125MB         31.8MB        
gcr.io/k8s-minikube/kicbase:v0.0.49                                                                   c7ddf4818024       1.91GB          539MB        
gcr.io/k8s-minikube/kicbase@sha256:e6daddbb1dc09ccd195c5605f65e2d38406c36ef36c5a492ffe805d9d36f4945   e6daddbb1dc0       1.91GB          539MB   U    
hello-world:latest                                                                                    ef54e839ef54       25.9kB         9.52kB   U    
sumina46/wait-for-it:latest                                                                           d7f14b742f5b       14.6MB         4.19MB        
```

## minikube image list

```
registry.k8s.io/pause:3.10.1
registry.k8s.io/kube-scheduler:v1.35.0
registry.k8s.io/kube-proxy:v1.35.0
registry.k8s.io/kube-controller-manager:v1.35.0
registry.k8s.io/kube-apiserver:v1.35.0
registry.k8s.io/etcd:3.6.6-0
registry.k8s.io/coredns/coredns:v1.13.1
gcr.io/k8s-minikube/storage-provisioner:v5
docker.io/library/booking-test:latest
docker.io/library/booking-service:latest
```
