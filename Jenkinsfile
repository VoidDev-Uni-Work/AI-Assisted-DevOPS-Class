pipeline {
    agent any

    triggers {
        pollSCM('* * * * *')
    }

    tools {
        go "1.27.3"
    }

    environment {
        IMAGE = 'registry.iximiuz.com/test-go:latest'
        CONTAINER_NAME = 'ai-assisted-devops-class'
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
                    credentialsId: 'iximiuz-registry',
                    usernameVariable: 'REGISTRY_USER',
                    passwordVariable: 'REGISTRY_PASSWORD'
                )]) {
                    sh '''
                        echo "$REGISTRY_PASSWORD" | docker login registry.iximiuz.com \
                          --username "$REGISTRY_USER" --password-stdin
                        docker build --pull -t "$IMAGE" .
                        docker push "$IMAGE"
                    '''
                }
            }
        }

        stage('Deploy to Docker VM') {
            steps {
                withCredentials([sshUserPrivateKey(
                    credentialsId: 'target-ssh',
                    keyFileVariable: 'SSH_KEY',
                    usernameVariable: 'SSH_USER'
                )]) {
                    sh '''
                        ssh -i "$SSH_KEY" -o BatchMode=yes -o StrictHostKeyChecking=accept-new \
                          "$SSH_USER@docker" "IMAGE='$IMAGE' CONTAINER_NAME='$CONTAINER_NAME' sh -s" <<'REMOTE'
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
