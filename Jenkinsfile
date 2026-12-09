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
                        docker logout registry.iximiuz.com
                    '''
                }
            }
        }
    }
}
