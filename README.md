# CNADAssignment2_T03_Team3

Note: Please ensure continuous location access is enabled from the registration or login page onward!

The solution we have developed is a user-friendly website designed to help the elderly conduct preliminary self-assessments from the comfort of their own homes. Vulnerable cases are flagged for further clinical evaluation by healthcare professionals. Our website is composed of several loosely-coupled features, including user management, assessments, appointments, and clinic information, all seamlessly integrated to ensure smooth operation. Users can easily register and log in, perform self-assessment exercises, book appointments, and access information about nearby clinics, including directions on how to reach them. This cohesive design allows us to provide a comprehensive, accessible platform that supports the elderly in managing their health while ensuring timely intervention when necessary.

Key Features:

- General

  - Multi-language translation

- User Service

  - Registration
  - Login
  - View profile details
  - Update profile details

- Assessment Service

  - Display assessment questions page by page
  - Each question has a guide on how to perform the exercise
  - Submit assessment responses
  - Calculate if users should seek further assessment
  - View assessment results history

- Appointment Service

  - View available appointment time slots
  - Book appointments
  - View past appointments
  - Update appointment details
  - Delete appointment

- Clinic Service
  - Display the clinics that are the nearest to users
  - Display map with Google API with real-time location tracking
  - Open clinic locations with Google Map

Link to our Architecture Diagram: [https://lucid.app/lucidspark/df3bd7b1-31e0-44a3-8f3c-5d13a8042552/edit?viewport_loc=-2544%2C-692%2C5120%2C2622%2C0_0&invitationId=inv_b5a56f20-553b-47be-a8ea-4c241e0e28df](https://lucid.app/lucidspark/df3bd7b1-31e0-44a3-8f3c-5d13a8042552/edit?viewport_loc=-2544%2C-692%2C5120%2C2622%2C0_0&invitationId=inv_b5a56f20-553b-47be-a8ea-4c241e0e28df)

Architecture Diagram Image: ![image](https://github.com/user-attachments/assets/ed942581-8cf1-4057-a108-b4672e7b8db6)



The design of this microservices-based system focuses on achieving modularity, scalability, and efficient communication through RESTful APIs. The core functionality is distributed across several independent microservices, each responsible for a specific domain, ensuring clear separation of concerns. To maintain data consistency and reduce redundancy, all server components share a centralised database, with each microservice interacting with its designated table and any other relevant tables within the database. This design choice allows for streamlined data management while enabling microservices to operate independently, facilitating scalability, ease of maintenance, and flexibility for future enhancements. The program is decomposed into coherent and reusable units with high cohesion and loose coupling, making it easier to modify or extend individual services without affecting the overall system. The architecture is cloud-native compatible, adopting cloud best practices such as containerization, automated scaling, and managed services to maximize operational efficiency. Cloud-native concepts are well-utilized to ensure the system can efficiently recover from failures, minimizing any impact on business operations and maintaining high availability and resilience. By leveraging cloud infrastructure, the system is designed to automatically handle failures and scale as needed, maximizing ROI and ensuring continuous, uninterrupted service to users.

The User Service is responsible for handling user-related functionalities. It allows users to register and log in to the platform, ensuring a secure and personalized experience. Once logged in, users can view and update their profile details, enabling them to maintain accurate and up-to-date information. This service ensures smooth management of user accounts, from registration to profile management.

The Assessment Service is responsible for delivering a seamless experience by presenting assessment questions to users, one at a time, and collecting their responses. Each question is accompanied by a helpful guide to assist users who may need clarification on how to perform the exercises. The service also processes the responses to identify whether users should seek further evaluation, ensuring that potential vulnerabilities are flagged in a timely manner. Additionally, it securely stores users' assessment history, offering easy access for tracking progress and revisiting past assessments to monitor improvements over time.

The Appointment Service handles appointment scheduling for users. It provides real-time availability of appointment time slots, allowing users to book appointments based on their preferred times. Users can also view, update, and delete their past appointments, making it easier for them to manage and keep track of their healthcare engagements. This flexibility ensures users have full control over their appointments, helping them stay organized and adjust plans when necessary.

The Clinic Service is responsible for providing users with detailed clinic information. Using the Google API, it displays an interactive map with real-time location tracking, allowing users to easily find clinic locations nearby. The service also integrates with Google Maps to offer step-by-step directions to clinics, ensuring users can easily navigate to their healthcare destinations. Additionally, the service displays the nearest clinics to the user, enhancing accessibility and convenience for users seeking healthcare services.

Each service operates independently and runs on a different port number to ensure clear separation and prevent conflicts when handling requests. For instance, the User Service, Assessment Service, Appointment Service, and Clinic Service each run on distinct ports, allowing them to function autonomously while still communicating efficiently through the API Gateway. Running services on different ports avoids port conflicts, ensuring that multiple services can operate on the same host machine or within a containerized environment without interfering with one another. This design also enhances scalability, as each microservice can scale independently by deploying multiple instances on different ports to handle varying loads. Additionally, fault isolation is improved, meaning if one service encounters an issue, such as a crash or high traffic, it does not directly impact the functionality of other services. Furthermore, this approach facilitates load balancing, as multiple instances of a service can be deployed across different ports, allowing traffic to be distributed efficiently. Additionally, Docker was used to package the application into a container, ensuring a consistent runtime environment across different machines. This containerization simplifies deployment, enhances portability, and allows for better resource management. By using Docker Compose, multiple services can be orchestrated efficiently, enabling seamless scaling, automated service discovery, and easier maintenance. This approach also streamlines updates and rollbacks, reducing downtime and improving overall system reliability.

The API Gateway facilitates communication between the client-side UIs and the server-side microservices, ensuring a seamless interaction between all services. It routes incoming requests from users to the relevant microservices, including User Service, Assessment Service, Appointment Service, and Clinic Service. This architecture promotes modularity and clear separation of concerns, with the client-side logic handling the user interface while the API Gateway processes requests to the appropriate server-side services.

The centralised database, ElderlyAssssmentDB, ensures consistency across the system, with each table representing a distinct data domain. By sharing a single database, the architecture minimizes duplication of data while maintaining clear boundaries between microservices. This design balances modularity and centralized data management, allowing the system to scale and adapt to changing requirements efficiently. Overall, this architecture is robust, flexible, and designed for scalability, supporting independent updates and maintenance of microservices.

To set up and run the microservices, follow these steps. Firstly, clone the repository into your local machine from GitHub and ensure that Go and MySQL are installed. Secondly, install the required packages, which are "github.com/go-sql-driver/mysql" for connecting to the database, "github.com/joho/godotenv" for loading the environment variables from the env file and "github.com/gorilla/mux" for routing incoming HTTP requests to the appropriate handler functions based on URL patterns and HTTP methods. Thirdly, update the password in the environment (.env) file to match the one you set for MySQL database access. Fourhtly, update the go.mod file by changing the module name to match the name of the folder containing all the project files. Fifthly, modify the main.go file by updating the controller path to reflect your folder structure. The path should include your folder name, followed by the name of the nested folder, and "client" (e.g., "CNADAssignment2_T03_Team3/client"). Lastly, in the client folder, update the model path in all files to point to your folder name, followed by the nested folder and "server" (e.g., "CNADAssignment2_T03_Team3/server"). Once these modifications are complete, you can execute the main.go file to run the entire application.

Steps to run the application with Docker

- Open Docker Desktop
- Create new terminal
- cd to where the project folder is(e.g. c:\..\..\CNADAssignment2_T03_Team3)
- Create a new network: docker network create cnad-network
- Build the image by running this command: docker build -t cnad-assignment2 .
- Build the project container: docker run -p 8080:8080 -p 8081:8081 -p 8082:8082 -p 8083:8083 cnad-assignment2
- Control + C to enable typing in the terminal
- Build MYSQL image and container with linkage to cnad-network: docker run -d --name my_mysql_db --network cnad-network -e MYSQL_ROOT_PASSWORD=password123 -e MYSQL_DATABASE=ElderlyAssessmentDB -e MYSQL_USER=myuser -e MYSQL_PASSWORD=password123 -p 3306:3306 mysql:latest
- Make sure both containers are running in Docker
- Link the container of your project to the same network as MYSQL container : docker network connect cnad-network (project container name)
- Start a shell session inside the project container: docker exec -it (project container name) sh
- Download MYSQL client inside the container to connect to a remote MYSQL database: apt update && apt install -y default-mysql-client
- Log into the database: mysql -h my_mysql_db -u myuser -ppassword123 ElderlyAssessmentDB
- Create and insert tables and data from ElderlyAssessment.sql file.
- Exit out of MYSQL database and within the container by typing "EXIT;"
- Restart the project container
- Browse the project in your webpage

References
- https://www.skimble.com/exercises/1100-lateral-leg-lifts-how-to-do-exercise
- https://www.youtube.com/embed/L3EJ6R5CrOg?si=fZf9gdL84TQHheJN
- https://www.youtube.com/embed/sYAGbGEQMGE?si=MBsiN7va5qR8P17Y
- https://s3assets.skimble.com/assets/5724/skimble-workout-trainer-exercise-lateral-leg-lifts-2_iphone.jpg
- https://www.youtube.com/embed/TLGgc3NBNjY?si=Wj4r6A1ub06ylcib&start=410
- https://www.youtube.com/embed/ZUuYbRgcHmg?si=9Ll3iI85EtpeRDwS
- https://www.youtube.com/embed/WCFCdxzFBa4?si=FAYDFzK10_irFySQ
- https://lottiefiles.com/free-animation/tick-zHEhLpppxU
- https://lottiefiles.com/free-animation/cross-CFtVpSYnPX
