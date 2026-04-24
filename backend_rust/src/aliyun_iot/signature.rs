//! Signature generation for Aliyun IoT authentication
//! 
//! Aliyun IoT uses HMAC-SHA1 signatures for device authentication.

use hmac::{Hmac, Mac};
use sha1::Sha1;
use base64::{Engine as _, engine::general_purpose::STANDARD as BASE64};
use std::collections::HashMap;

type HmacSha1 = Hmac<Sha1>;

/// Generate signature for Aliyun IoT authentication
pub struct SignatureGenerator;

impl SignatureGenerator {
    /// Generate MQTT password with signature
    /// 
    /// The password format is a hex-encoded HMAC-SHA1 signature of the clientId and timestamp
    /// using the deviceSecret as the key.
    /// 
    /// # Arguments
    /// * `device_secret` - Device secret from Aliyun IoT console
    /// * `client_id` - MQTT client ID (including securemode parameters)
    /// 
    /// # Returns
    /// Hex-encoded HMAC-SHA1 signature
    pub fn generate_mqtt_password(device_secret: &str, client_id: &str) -> String {
        let mut mac = HmacSha1::new_from_slice(device_secret.as_bytes())
            .expect("HMAC can take key of any size");
        mac.update(client_id.as_bytes());
        let result = mac.finalize();
        let code_bytes = result.into_bytes();
        
        // Convert to hex string
        code_bytes.iter().map(|b| format!("{:02x}", b)).collect()
    }

    /// Generate AMQP password with signature
    /// 
    /// For AMQP connection, the password is a Base64-encoded HMAC-SHA1 signature
    /// 
    /// # Arguments
    /// * `access_key_secret` - RAM Access Key Secret
    /// * `sign_content` - Content to sign (usually includes timestamp)
    /// 
    /// # Returns
    /// Base64-encoded HMAC-SHA1 signature
    pub fn generate_amqp_password(access_key_secret: &str, sign_content: &str) -> String {
        let mut mac = HmacSha1::new_from_slice(access_key_secret.as_bytes())
            .expect("HMAC can take key of any size");
        mac.update(sign_content.as_bytes());
        let result = mac.finalize();
        let code_bytes = result.into_bytes();
        
        BASE64.encode(&code_bytes)
    }

    /// Build sign content for AMQP authentication
    /// 
    /// Format: groupId + "|" + timestamp
    pub fn build_amqp_sign_content(group_id: &str, timestamp: i64) -> String {
        format!("{}|{}", group_id, timestamp)
    }

    /// Generate signature map for MQTT connection parameters
    /// 
    /// Returns a HashMap with all necessary parameters for MQTT connection
    pub fn build_mqtt_params(
        product_key: &str,
        device_name: &str,
        device_secret: &str,
        client_id: &str,
    ) -> HashMap<String, String> {
        let password = Self::generate_mqtt_password(device_secret, client_id);
        let username = format!("{}&{}", device_name, product_key);

        let mut params = HashMap::new();
        params.insert("username".to_string(), username);
        params.insert("password".to_string(), password);
        params.insert("client_id".to_string(), client_id.to_string());

        params
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn test_mqtt_password_generation() {
        let device_secret = "test_secret_123";
        let client_id = "test_device|securemode=2,signmethod=hmacsha1,timestamp=1234567890|";
        
        let password = SignatureGenerator::generate_mqtt_password(device_secret, client_id);
        
        // Password should be 40 characters (SHA1 produces 20 bytes, hex encoded = 40 chars)
        assert_eq!(password.len(), 40);
        
        // Password should be valid hex
        u64::from_str_radix(&password[..8], 16).unwrap();
    }

    #[test]
    fn test_amqp_sign_content() {
        let group_id = "GID_test_group";
        let timestamp = 1234567890i64;
        
        let content = SignatureGenerator::build_amqp_sign_content(group_id, timestamp);
        
        assert_eq!(content, "GID_test_group|1234567890");
    }

    #[test]
    fn test_amqp_password_generation() {
        let access_key_secret = "test_access_key_secret";
        let sign_content = "GID_test|1234567890";
        
        let password = SignatureGenerator::generate_amqp_password(access_key_secret, sign_content);
        
        // Password should be non-empty Base64 string
        assert!(!password.is_empty());
        
        // Should be valid Base64
        BASE64.decode(&password).unwrap();
    }
}
