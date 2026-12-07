pipeline {
    agent any

    triggers {
        pollSCM('* * * * *')
    }

    tools {
        go "1.27.3"
    }

    environment {
        IMAGE = 'ttl.sh/voiddev-uni-work-ai-assisted-devops-class:2h'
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
                sh 'docker build --pull -t "$IMAGE" .'
                sh 'docker push "$IMAGE"'
            }
        }

        stage('Deploy to Docker VM') {
            steps {
                withCredentials([sshUserPrivateKey(
                    credentialsId: 'target-ssh',
                    keyFileVariable: 'SSH_KEY',
                    usernameVariable: 'SSH_USER'
                )]) {
                    // The VM is reached over SSH, not used as a Jenkins agent.
                    // Wait for the Docker health check so deployment success means healthy.
                    sh '''
                        ssh -i "$SSH_KEY" -o BatchMode=yes -o StrictHostKeyChecking=accept-new "$SSH_USER@docker" \
                          "docker pull $IMAGE && \
                           (docker rm -f $CONTAINER_NAME >/dev/null 2>&1 || true) && \
                           docker run -d --name $CONTAINER_NAME --restart unless-stopped -p 4444:4444 $IMAGE && \
                           for i in \$(seq 1 30); do \
                             status=\$(docker inspect --format='{{.State.Health.Status}}' $CONTAINER_NAME); \
                             [ \"\$status\" = healthy ] && exit 0; \
                             sleep 2; \
                           done; \
                           docker logs $CONTAINER_NAME; exit 1"
                    '''
                }
            }
        }
    }
}
