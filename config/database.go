package config

import (
    "log"
    "os"
    "time"
    
    "blog-api/models"
    
    "github.com/glebarez/sqlite"
    "gorm.io/gorm"
    "gorm.io/gorm/logger"
)

var DB *gorm.DB

func ConnectDatabase() {
    var err error
    
    dbFile := os.Getenv("DB_FILE")
    if dbFile == "" {
        dbFile = "blog.db"
    }
    
    gormConfig := &gorm.Config{
        Logger: logger.Default.LogMode(logger.Info),
        NowFunc: func() time.Time {
            return time.Now().Local()
        },
    }
    
    DB, err = gorm.Open(sqlite.Open(dbFile), gormConfig)
    if err != nil {
        log.Fatal("❌ Failed to connect to database:", err)
    }
    
    sqlDB, err := DB.DB()
    if err != nil {
        log.Fatal("❌ Failed to get database instance:", err)
    }
    
    sqlDB.SetMaxIdleConns(5)
    sqlDB.SetMaxOpenConns(10)
    sqlDB.SetConnMaxLifetime(time.Hour)
    
    if err := DB.AutoMigrate(&models.Post{}); err != nil {
        log.Fatal("❌ Failed to migrate database:", err)
    }
    
    log.Println("✅ Database connected and migrated successfully!")
    log.Printf("📁 Database file: %s", dbFile)
}

func CloseDatabase() {
    sqlDB, err := DB.DB()
    if err != nil {
        log.Println("❌ Error getting database instance:", err)
        return
    }
    
    if err := sqlDB.Close(); err != nil {
        log.Println("❌ Error closing database:", err)
        return
    }
    
    log.Println("✅ Database connection closed")
}