// from performance to security engineerng 
// our hash map has function 
function hash(key){
  let hashCode = 0;

  const primeNumber = 31;

  for(let i=0; i< key.length; i++){
    hashCode = Math.imul(hashCode, primeNumber) + key.charCodeAt(i);

    hashCode >>>= 0
  }
  return hashCode;
}
// useful for learning
// it is not designed to ressist delibrate hash-collision attacks

// what if our public API that acepts user-controlled keys

const cache = new HashMap();
app.post("/cache", (req, res) => {
  const {key, value} = req.body;
  cache.set(key, value);
  res.sendStatus(200);
});

// If an attacker can construct many distinct keys that map to the same bucket, those entries create a long linked list.
// For example:
// Bucket 7:
  // Key A → Key B → Key C → Key D → ... → Key N

// A lookup might now need to compare many keys.
// Instead of expected constant-time behavior, the operation approaches:
// if an app processess many such operations CPU consumption can incrraese substantially.
  // this is a form of DENIAL-OF-SERVICE RISK

// Why does a prime multiplier not solve this?
// A polynomial hash using a prime multiplier can improve distribution for ordinary inputs.

// But distribution quality and adversarial collision resistance are different properties.

// A hash function can distribute normal keys well and still be predictable enough for an attacker to generate collisions.

// What do production systems do?
// Common defensive techniques include:
// 1. Use a keyed or randomized hash function where appropriate.
// 2. Limit the number and size of user-supplied keys.
// 3. Limit the number of entries per request or tenant.
// 4. Apply request rate limits.
// 5. Monitor abnormal CPU consumption and collision behavior.
// 6. Use well-maintained language-runtime collections rather than custom hash tables for untrusted inputs.
// A keyed hash function uses a secret key as part of the hashing process. An attacker who cannot predict that key has a harder time precomputing collisions.

// One example of a hash design used in security-sensitive hash-table contexts is SipHash.

// Important: SipHash is not a password-hashing algorithm. Do not confuse hash-table collision protection with password storage.


