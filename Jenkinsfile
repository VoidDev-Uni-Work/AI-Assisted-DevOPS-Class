pipeline {
    agent any

    triggers {
        pollSCM('* * * * *')
    }

    tools {
        go "1.27.3"
    }

    environment {
        DOCKER_IMAGE_NAME = 'myapp'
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

        stage('Build and Push ttl.sh Image') {
            steps {
                sh '''
                    set -eu
                    IMAGE="ttl.sh/${DOCKER_IMAGE_NAME}-${BUILD_NUMBER}:1h"
                    docker build --pull -t "$IMAGE" .
                    docker push "$IMAGE"
                '''
            }
        }
    }
}
