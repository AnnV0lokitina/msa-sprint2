# Логи подов и сервисов

## kubectl get pods

```
NAME                               READY   STATUS    RESTARTS   AGE
booking-service-759648cd6c-tffhd   1/1     Running   0          64m
booking-test-84dc7bdd84-m4mqn      1/1     Running   0          62m
```

## kubectl get services

```
NAME              TYPE        CLUSTER-IP      EXTERNAL-IP   PORT(S)   AGE
booking-service   ClusterIP   10.107.198.13   <none>        80/TCP    64m
booking-test      ClusterIP   10.99.19.35     <none>        80/TCP    62m
kubernetes        ClusterIP   10.96.0.1       <none>        443/TCP   20h
```
