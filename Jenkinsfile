pipeline {
    agent any

    triggers {
        pollSCM('* * * * *')
    }

    tools {
        go "1.27.3"
    }

    stages {
        stage('Test') {
            steps {
                sh 'go test ./...'
            }
        }

        stage('Build') {
            steps {
                sh 'go build -o main main.go'
            }
        }

        stage('Build and Push Docker Image') {
            steps {
                withCredentials([usernamePassword(
                    credentialsId: 'dockerhub',
                    usernameVariable: 'HUB_USER',
                    passwordVariable: 'HUB_TOKEN'
                )]) {
                    sh '''
                        set +x
                        set -eu
                        trap 'docker logout docker.io >/dev/null 2>&1 || true' EXIT
                        IMAGE="docker.io/${HUB_USER}/cs406-app:${BUILD_NUMBER}"
                        printf '%s' "$HUB_TOKEN" | docker login --username "$HUB_USER" --password-stdin
                        docker build --pull -t "$IMAGE" .
                        docker push "$IMAGE"
                    '''
                }
            }
        }

        stage('Deploy to Docker VM') {
            steps {
                withCredentials([
                    usernamePassword(
                        credentialsId: 'dockerhub',
                        usernameVariable: 'HUB_USER',
                        passwordVariable: 'HUB_TOKEN'
                    ),
                    sshUserPrivateKey(
                        credentialsId: 'target-ssh',
                        keyFileVariable: 'SSH_KEY',
                        usernameVariable: 'SSH_USER'
                    )
                ]) {
                    sh '''
                        set -eu
                        IMAGE="docker.io/${HUB_USER}/cs406-app:${BUILD_NUMBER}"
                        ssh -i "$SSH_KEY" \
                          -o BatchMode=yes \
                          -o StrictHostKeyChecking=yes \
                          -o IdentitiesOnly=yes \
                          "$SSH_USER@docker" "IMAGE='$IMAGE' CONTAINER_NAME='cs406-app' sh -s" <<'REMOTE'
                        set -eu
                        docker pull "$IMAGE"
                        docker rm -f "$CONTAINER_NAME" >/dev/null 2>&1 || true
                        docker run -d --name "$CONTAINER_NAME" --restart unless-stopped -p 4444:4444 "$IMAGE"

                        i=0
                        while [ "$i" -lt 30 ]; do
                            status=$(docker inspect --format='{{.State.Health.Status}}' "$CONTAINER_NAME" 2>/dev/null || true)
                            if [ "$status" = healthy ]; then
                                exit 0
                            fi
                            if [ "$status" = unhealthy ]; then
                                break
                            fi
                            sleep 2
                            i=$((i + 1))
                        done

                        docker logs "$CONTAINER_NAME"
                        echo "Container did not become healthy (last status: ${status:-unknown})" >&2
                        exit 1
REMOTE
                    '''
                }
            }
        }
    }
}
