<?php
namespace Library;

use Illuminate\Support\Facades\Http;

class AlipayF2F {
    private $appId;
    private $privateKey;
    private $alipayPublicKey;
    private $signType = 'RSA2';
    public $bizContent;
    public $method;
    public $notifyUrl;
    public $response;

    public function __construct()
    {
    }

    public function verify($data): bool
    {
        if (is_string($data)) {
            parse_str($data, $data);
        }
        $sign = $data['sign'];
        unset($data['sign']);
        unset($data['sign_type']);
        ksort($data);
        $data = $this->buildQuery($data);
        $publicPem = $this->normalizePemKey((string) $this->alipayPublicKey, 'PUBLIC KEY');
        $publicKeyId = openssl_get_publickey($publicPem);
        if ($publicKeyId === false) {
            throw new \RuntimeException('Invalid Alipay public key: ' . (openssl_error_string() ?: 'unknown OpenSSL error'));
        }
        if ("RSA2" == $this->signType) {
            $result = (openssl_verify($data, base64_decode($sign), $publicKeyId, OPENSSL_ALGO_SHA256) === 1);
        } else {
            $result = (openssl_verify($data, base64_decode($sign), $publicKeyId) === 1);
        }
        return $result;
    }

    public function setBizContent($bizContent = [])
    {
        $this->bizContent = json_encode($bizContent);
    }

    public function setMethod($method)
    {
        $this->method = $method;
    }

    public function setAppId($appId)
    {
        $this->appId = $appId;
    }

    public function setPrivateKey($privateKey)
    {
        $this->privateKey = $privateKey;
    }

    public function setAlipayPublicKey($alipayPublicKey)
    {
        $this->alipayPublicKey = $alipayPublicKey;
    }

    public function setNotifyUrl($url)
    {
        $this->notifyUrl = $url;
    }

    public function send()
    {
        $response = Http::get('https://openapi.alipay.com/gateway.do', $this->buildParam())->json();
        $resKey = str_replace('.', '_', $this->method) . '_response';
        if (!isset($response[$resKey])) throw new \Exception('Yêu cầu Alipay thất bại');
        $response = $response[$resKey];
        if ($response['msg'] !== 'Success') throw new \Exception($response['sub_msg']);
        $this->response = $response;
    }

    public function getQrCodeUrl()
    {
        $response = $this->response;
        if (!isset($response['qr_code'])) throw new \Exception('Không lấy được mã QR thanh toán');
        return $response['qr_code'];
    }

    public function getResponse()
    {
        return $this->response;
    }

    public function buildParam(): array
    {
        $shanghaiNow = (new \DateTimeImmutable('now', new \DateTimeZone('Asia/Shanghai')))->format('Y-m-d H:i:s');
        $params = [
            'app_id' => $this->appId,
            'method' => $this->method,
            'charset' => 'UTF-8',
            'sign_type' => $this->signType,
            'timestamp' => $shanghaiNow,
            'biz_content' => $this->bizContent,
            'version' => '1.0',
            '_input_charset' => 'UTF-8'
        ];
        if ($this->notifyUrl) $params['notify_url'] = $this->notifyUrl;
        ksort($params);
        $params['sign'] = $this->buildSign($this->buildQuery($params));
        return $params;
    }

    public function buildQuery($query)
    {
        if (!$query) {
            throw new \Exception('Lỗi tạo tham số');
        }
        //Sắp xếp tham số
        ksort($query);

        //Ghép lại tham số
        $params = array();
        foreach ($query as $key => $value) {
            $params[] = $key . '=' . $value;
        }
        $data = implode('&', $params);
        return $data;
    }

    /**
     * Normalize PEM content from a file path, full PEM string, or raw base64 body.
     */
    public function normalizePemKey(string $keyInput, string $defaultHeader = 'RSA PRIVATE KEY'): string
    {
        $raw = trim($keyInput);
        if ($raw === '') {
            throw new \InvalidArgumentException('Alipay key cannot be empty');
        }

        // Load from file path when given a single-line path without PEM delimiters.
        if (
            strpos($raw, "\n") === false &&
            strpos($raw, "\r") === false &&
            strpos($raw, '-----BEGIN ') === false &&
            strlen($raw) <= 4096 &&
            @is_file($raw)
        ) {
            $loaded = @file_get_contents($raw);
            if ($loaded === false || trim($loaded) === '') {
                throw new \RuntimeException('Unable to read Alipay key file: ' . $raw);
            }
            $raw = trim($loaded);
        }

        // Support escaped "\n" sequences stored inside single-line env values.
        if (strpos($raw, '\n') !== false && strpos($raw, "\n") === false) {
            $raw = str_replace('\n', "\n", $raw);
        }
        $raw = str_replace(["\r\n", "\r"], "\n", $raw);

        if (preg_match('/-----BEGIN ([A-Z0-9 ]+)-----(.*?)-----END \1-----/s', $raw, $m)) {
            $label = trim($m[1]);
            $body = preg_replace('/\s+/', '', $m[2]);
            if ($body === '' || base64_decode($body, true) === false) {
                throw new \InvalidArgumentException('Malformed PEM key payload');
            }
            return "-----BEGIN {$label}-----\n" . trim(chunk_split($body, 64, "\n")) . "\n-----END {$label}-----";
        }

        $body = preg_replace('/\s+/', '', $raw);
        if ($body === '' || base64_decode($body, true) === false) {
            throw new \InvalidArgumentException('Alipay key is neither a readable path, PEM block, nor valid base64');
        }
        return "-----BEGIN {$defaultHeader}-----\n" . trim(chunk_split($body, 64, "\n")) . "\n-----END {$defaultHeader}-----";
    }

    private function buildSign(string $signData): string
    {
        $rawPrivateKey = (string) $this->privateKey;
        $privatePem = $this->normalizePemKey($rawPrivateKey, 'RSA PRIVATE KEY');
        $privateId = openssl_pkey_get_private($privatePem, '');

        // If caller passed raw base64 PKCS#8 without headers, retry with PRIVATE KEY header.
        if ($privateId === false && strpos($rawPrivateKey, '-----BEGIN ') === false) {
            $pkcs8Pem = $this->normalizePemKey($rawPrivateKey, 'PRIVATE KEY');
            $privateId = openssl_pkey_get_private($pkcs8Pem, '');
        }
        if ($privateId === false) {
            throw new \RuntimeException('Invalid Alipay private key: ' . (openssl_error_string() ?: 'unknown OpenSSL error'));
        }

        $signature = '';
        $algo = ("RSA2" == $this->signType) ? OPENSSL_ALGO_SHA256 : OPENSSL_ALGO_SHA1;
        $signed = openssl_sign($signData, $signature, $privateId, $algo);

        if (!$signed) {
            throw new \RuntimeException('OpenSSL signing failed: ' . (openssl_error_string() ?: 'unknown OpenSSL error'));
        }

        return base64_encode($signature);
    }
}
