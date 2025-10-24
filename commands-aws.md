 ```bash
aws configure #  se utiliza para configurar las credenciales y la configuración predeterminada para interactuar con los servicios de AWS mediante la CLI (Command Line Interface).
 ```
 ```bash
 aws sts get-caller-identity #  se utiliza para obtener información sobre la identidad del usuario o rol que está ejecutando el comando en AWS. Es útil para verificar quién está autenticado y qué credenciales se están utilizando.
 ```

 ```bash
eksctl create cluster --name test-cluster --region us-east-1 --zones us-east-1a,us-east-1b --without-nodegroup # se utiliza para crear un clúster de Kubernetes administrado por Amazon Elastic Kubernetes Service (EKS). En este caso, el comando incluye la opción --without-nodegroup, lo que significa que se creará el clúster sin un grupo de nodos (NodeGroup).
 ```

 ```bash
eksctl create nodegroup --cluster=test-cluster --name=test-workers --node-type=t3.medium --nodes=1 --nodes-min=1 --nodes-max=3 --asg-access --spot # se utiliza para agregar un grupo de nodos (NodeGroup) a un clúster de Kubernetes existente en Amazon Elastic Kubernetes Service (EKS). En este caso, el comando incluye opciones específicas para configurar el grupo de nodos, como el tipo de instancia, el tamaño del grupo y el uso de instancias Spot.
 ```