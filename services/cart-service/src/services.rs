use crate::error::CartError;
use crate::models::*;
use chrono::Utc;
use mongodb::{
    bson::{doc, oid::ObjectId, to_document},
    Collection, Database,
};
use uuid::Uuid;

pub struct CartService {
    collection: Collection<Cart>,
}

impl CartService {
    pub fn new(db: Database) -> Self {
        Self {
            collection: db.collection::<Cart>("carts"),
        }
    }

    pub async fn get_cart(&self, user_id: Option<i32>, session_id: Option<String>) -> Result<Cart, CartError> {
        let filter = if let Some(uid) = user_id {
            doc! { "userId": uid, "status": "active" }
        } else if let Some(sid) = session_id {
            doc! { "sessionId": sid, "status": "active" }
        } else {
            return Err(CartError::BadRequest("User ID or Session ID required".to_string()));
        };

        match self.collection.find_one(filter, None).await? {
            Some(cart) => Ok(cart),
            None => {
                // Create a new cart if not found
                let cart = Cart::new(user_id, session_id);
                self.create_cart(cart).await
            }
        }
    }

    pub async fn create_cart(&self, mut cart: Cart) -> Result<Cart, CartError> {
        let result = self.collection.insert_one(&cart, None).await?;
        cart.id = Some(result.inserted_id.as_object_id().unwrap());
        Ok(cart)
    }

    pub async fn add_item(
        &self,
        user_id: Option<i32>,
        session_id: Option<String>,
        item_request: AddItemRequest,
    ) -> Result<Cart, CartError> {
        let mut cart = self.get_cart(user_id, session_id).await?;
        
        let cart_item = CartItem {
            product_id: item_request.product_id,
            product_name: item_request.product_name,
            product_sku: item_request.product_sku,
            quantity: item_request.quantity,
            price: item_request.price,
            total_price: item_request.price * item_request.quantity as f64,
            added_at: Utc::now(),
        };

        cart.add_item(cart_item);
        self.update_cart(&cart).await?;
        Ok(cart)
    }

    pub async fn update_item(
        &self,
        user_id: Option<i32>,
        session_id: Option<String>,
        product_id: i32,
        quantity: i32,
    ) -> Result<Cart, CartError> {
        let mut cart = self.get_cart(user_id, session_id).await?;
        cart.update_item_quantity(product_id, quantity)
            .map_err(|e| CartError::BadRequest(e))?;
        self.update_cart(&cart).await?;
        Ok(cart)
    }

    pub async fn remove_item(
        &self,
        user_id: Option<i32>,
        session_id: Option<String>,
        product_id: i32,
    ) -> Result<Cart, CartError> {
        let mut cart = self.get_cart(user_id, session_id).await?;
        cart.remove_item(product_id)
            .map_err(|e| CartError::BadRequest(e))?;
        self.update_cart(&cart).await?;
        Ok(cart)
    }

    pub async fn clear_cart(
        &self,
        user_id: Option<i32>,
        session_id: Option<String>,
    ) -> Result<Cart, CartError> {
        let mut cart = self.get_cart(user_id, session_id).await?;
        cart.clear();
        self.update_cart(&cart).await?;
        Ok(cart)
    }

    pub async fn merge_carts(&self, session_id: String, user_id: i32) -> Result<Cart, CartError> {
        // Get session cart
        let session_cart = self.get_cart(None, Some(session_id.clone())).await.ok();
        
        // Get user cart
        let mut user_cart = self.get_cart(Some(user_id), None).await?;
        
        // Merge items from session cart to user cart
        if let Some(mut s_cart) = session_cart {
            for item in s_cart.items {
                user_cart.add_item(item);
            }
            
            // Mark session cart as converted
            s_cart.status = CartStatus::Converted;
            s_cart.updated_at = Utc::now();
            self.update_cart(&s_cart).await?;
        }
        
        self.update_cart(&user_cart).await?;
        Ok(user_cart)
    }

    pub async fn checkout(
        &self,
        user_id: Option<i32>,
        session_id: Option<String>,
    ) -> Result<CheckoutResponse, CartError> {
        let mut cart = self.get_cart(user_id, session_id).await?;
        
        if cart.items.is_empty() {
            return Err(CartError::BadRequest("Cart is empty".to_string()));
        }

        let order_id = Uuid::new_v4().to_string();
        let items = cart.items.clone();
        let total_price = cart.total_price;

        // Mark cart as converted
        cart.status = CartStatus::Converted;
        cart.updated_at = Utc::now();
        self.update_cart(&cart).await?;

        // Here you would typically:
        // 1. Create an order in the orders service
        // 2. Reserve stock in the stock service
        // 3. Process payment
        // 4. Send order confirmation

        Ok(CheckoutResponse {
            order_id,
            items,
            total_price,
            message: "Checkout initiated successfully".to_string(),
        })
    }

    async fn update_cart(&self, cart: &Cart) -> Result<(), CartError> {
        let filter = doc! { "_id": cart.id.as_ref().unwrap() };
        let update = doc! { "$set": to_document(cart)? };
        self.collection.update_one(filter, update, None).await?;
        Ok(())
    }

    pub async fn cleanup_abandoned_carts(&self) -> Result<u64, CartError> {
        let cutoff_time = Utc::now() - chrono::Duration::hours(24);
        let filter = doc! {
            "status": "active",
            "updatedAt": { "$lt": cutoff_time }
        };
        let update = doc! {
            "$set": {
                "status": "abandoned",
                "updatedAt": Utc::now()
            }
        };
        
        let result = self.collection.update_many(filter, update, None).await?;
        Ok(result.modified_count)
    }
}