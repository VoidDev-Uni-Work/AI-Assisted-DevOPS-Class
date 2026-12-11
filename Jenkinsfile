pipeline {
    agent any

    options {
        disableConcurrentBuilds()
        timeout(time: 10, unit: 'MINUTES')
    }

    tools {
        go "1.27.3"
    }

    environment {
        IMAGE_NAME = 'myapp'
        KUBERNETES_API = 'https://kubernetes:6443'
        KUBERNETES_TOKEN_CREDENTIAL = 'kubernetes-token'
        KUBERNETES_NAMESPACE = 'cs406'
    }

    stages {
        stage('Test') {
            steps {
                sh 'go test ./...'
            }
        }

        stage('Build and Push ttl.sh Image') {
            steps {
                sh '''
                    set -eu
                    IMAGE="ttl.sh/${IMAGE_NAME}-${BUILD_NUMBER}:1h"
                    docker build --pull -t "$IMAGE" .
                    docker push "$IMAGE"
                    printf '%s' "$IMAGE" > myapp-image.txt
                '''
            }
        }

        stage('Deploy Pod to Kubernetes') {
            steps {
                withCredentials([string(
                    credentialsId: "${KUBERNETES_TOKEN_CREDENTIAL}",
                    variable: 'K8S_TOKEN'
                )]) {
                    sh '''
                        set -eu
                        IMAGE="$(cat myapp-image.txt)"
                        KUBECTL="kubectl --server=${KUBERNETES_API} --token=${K8S_TOKEN} --insecure-skip-tls-verify=true"

                        $KUBECTL apply -f k8s/namespace.yaml
                        # Pod fields like probes are immutable; delete before recreating from the manifest.
                        $KUBECTL delete pod myapp --namespace=${KUBERNETES_NAMESPACE} --ignore-not-found=true --wait=true
                        sed "s|IMAGE_PLACEHOLDER|$IMAGE|g" k8s/pod.yaml | $KUBECTL apply -f -
                        $KUBECTL wait --for=condition=Ready pod/myapp --namespace=${KUBERNETES_NAMESPACE} --timeout=180s
                        $KUBECTL get pod myapp --namespace=${KUBERNETES_NAMESPACE} -o wide
                    '''
                }
            }
        }
    }

    post {
        always {
            sh 'rm -f myapp-image.txt'
        }
    }
}
