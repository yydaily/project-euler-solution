#include <iostream>
#include <vector>
using namespace std;
using Matrix = vector<vector<long long>>;

constexpr long long mod = 1000000007LL;

long long modPower(long long base, long long exponent) {
    long long result = 1LL;
    while (exponent > 0) {
        if ((exponent & 1) != 0) {
            result = result * base % mod;
        }
        base = base * base % mod;
        exponent >>= 1;
    }
    return result;
}

long long small(int width, int height) {
    // signedCount 为偶数方块方案数减奇数方块方案数。
    vector<long long> row(height);
    for (int j = 0; j < height; j++) {
        row[j] = mod - 1;
        if (j % 2 == 1) {
            row[j] = 1;
        }
    }
    long long signedCount = (mod - static_cast<long long>(height % 2)) % mod;
    for (int column = 1; column < width; column++) {
        // Only earlier heights of opposite parity change sign.
        long long cur = signedCount, other = signedCount;
        signedCount = 0;
        for (int j = 0; j < height; j++) {
            long long next = other + 2 * (mod - row[j]);
            row[j] = cur % mod;
            signedCount += row[j];
            other = cur;
            cur = next;
        }
        signedCount = signedCount % mod;
    }
    return ((modPower(static_cast<long long>(height), static_cast<long long>(width)) +
             signedCount) %
            mod) *
           ((mod + 1) / 2) % mod;
}

Matrix multiply(const Matrix& a, const Matrix& b, int size) {
    Matrix result(size, vector<long long>(size));
    for (int i = 0; i < size; i++) {
        for (int k = 0; k < size; k++) {
            long long factor = a[i][k];
            if (factor != 0) {
                for (int j = 0; j < size; j++) {
                    result[i][j] += factor * b[k][j];
                }
            }
            // Eight products and a reduced residue fit in signed 64 bits.
            if (k % 8 == 7 || k + 1 == size) {
                for (int j = 0; j < size; j++) result[i][j] %= mod;
            }
        }
    }
    return result;
}

Matrix power(Matrix base, long long exponent, int size) {
    Matrix result(size, vector<long long>(size));
    for (int i = 0; i < size; i++) {
        result[i][i] = 1;
    }
    while (exponent > 0) {
        if ((exponent & 1) != 0) {
            result = multiply(result, base, size);
        }
        exponent >>= 1;
        if (exponent > 0) {
            base = multiply(base, base, size);
        }
    }
    return result;
}

long long wide(long long width, int height) {
    Matrix transition(height, vector<long long>(height));
    for (int j = 0; j < height; j++) {
        for (int i = 0; i < height; i++) {
            transition[j][i] = 1;
            if (j > i && (j - i) % 2 == 1) {
                transition[j][i] = mod - 1;
            }
        }
    }
    Matrix paths = power(transition, width - 1, height);
    long long signedCount = 0LL;
    for (int j = 0; j < height; j++) {
        for (int i = 0; i < height; i++) {
            long long value = paths[j][i];
            if (i % 2 == 0) {
                value = mod - value;
            }
            signedCount = (signedCount + value) % mod;
        }
    }
    return ((modPower(static_cast<long long>(height), width) + signedCount) % mod) *
           ((mod + 1) / 2) % mod;
}

long long tall(int width, long long height) {
    // 固定高度奇偶性后，计数是关于 floor(height/2) 的至多 width 次多项式。
    // 用有限差分和 Newton 插值在目标高度求值。
    int parity = static_cast<int>(height % 2);
    vector<long long> diff(width + 1);
    for (int i = 0; i < width + 1; i++) {
        diff[i] = small(width, 2 * i + parity);
    }
    long long result = 0LL;
    long long binomial = 1LL;
    for (int k = 0; k < width + 1; k++) {
        result = (result + binomial * diff[0]) % mod;
        for (int i = 0; i < width - k; i++) {
            diff[i] = (diff[i + 1] - diff[i] + mod) % mod;
        }
        binomial = binomial * ((height / 2 - static_cast<long long>(k)) % mod) % mod;
        binomial = binomial * modPower(static_cast<long long>(k + 1), mod - 2) % mod;
    }
    return result;
}

int main() {
    long long big = 1000000000000LL;
    long long result = wide(big, 100) - wide(big, 99);
    result += small(10000, 10000) - small(10000, 9999);
    result += tall(100, big) - tall(100, big - 1);
    cout << (result + 3 * mod) % mod << "\n";
}
