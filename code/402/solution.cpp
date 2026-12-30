#include <algorithm>
#include <array>
#include <iostream>
#include <vector>
using namespace std;
using Matrix = vector<vector<long long>>;

constexpr long long mod = 1000000000LL;

int gcd(int a, int b) {
    while (b != 0) {
        int r = a % b;
        a = b;
        b = r;
    }
    return a;
}

auto coefficients() {
    // Add each term where its remainder indicator first becomes true.
    array<array<long long, 4>, 25> table{};
    for (int a = 1; a <= 24; ++a) {
        for (int b = 1; b <= 24; ++b) {
            int first = gcd(6 * gcd(4, 6 + a), 2 * (7 + 3 * a + b));
            for (int c = 1; c <= 24; ++c) {
                int weight = gcd(first, 1 + a + b + c);
                int hi = max({a, b, c}), mid = a + b + c - min({a, b, c}) - hi;
                table[0][3] += weight;
                for (int r : {a, b, c}) table[r][2] += weight;
                table[mid][1] += weight;
                table[hi][1] += 2 * weight;
                table[hi][0] += weight;
            }
        }
    }
    for (int r = 1; r < 24; ++r)
        for (int j = 0; j < 4; ++j) table[r][j] += table[r-1][j];
    return table;
}

long long sumGcd(long long n) {
    static const auto coeff = coefficients();
    long long total = 0;
    for (int j = 3; j >= 0; --j)
        total = (total * (n / 24) + coeff[n % 24][j]) % mod;
    return total;
}

Matrix multiply(const Matrix& a, const Matrix& b, int size) {
    Matrix result(size, vector<long long>(size));
    for (int i = 0; i < size; i++) {
        for (int k = 0; k < size; k++) {
            long long factor = a[i][k];
            if (factor != 0) {
                for (int j = 0; j < size; j++) {
                    result[i][j] = (result[i][j] + factor * b[k][j]) % mod;
                }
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

int main() {
    long long limit = 1234567890123LL;
    // F_i 模 24 的周期是 24。固定下标模 24 后，S(F_i) 是 F_i 的三次多项式。
    // 每隔 24 项，特征根为 u^j (-3 <= j <= 3)，其中 u+1/u=L_24。
    // 求前缀和再乘一个 (x-1)，得到 8 阶递推。
    long long trace = 103682LL;
    vector<long long> poly(9);
    poly[0] = 1;
    poly[1] = mod - 2;
    poly[2] = 1;
    int degree = 2;
    long long previous = 2LL;
    long long current = trace;
    for (int j = 1; j < 4; j++) {
        vector<long long> next(9);
        for (int k = 0; k < degree + 1; k++) {
            next[k] = (next[k] + poly[k]) % mod;
            next[k + 1] = (next[k + 1] + (mod - current) * poly[k]) % mod;
            next[k + 2] = (next[k + 2] + poly[k]) % mod;
        }
        poly = next;
        degree += 2;
        long long following = (trace * current - previous + mod) % mod;
        previous = current;
        current = following;
    }
    vector<long long> initial(8);
    int remainder = static_cast<int>(limit % 24);
    long long a = 1LL;
    long long b = 1LL;
    long long sum = 0LL;
    for (int i = 2; i < remainder + 7 * 24 + 1; i++) {
        sum = (sum + sumGcd(b)) % mod;
        if (i % 24 == remainder) {
            initial[(i - remainder) / 24] = sum;
        }
        long long next = (a + b) % (24 * mod);
        a = b;
        b = next;
    }
    Matrix shift(8, vector<long long>(8));
    for (int i = 0; i < 7; i++) {
        shift[i][i + 1] = 1;
    }
    for (int i = 0; i < 8; i++) {
        shift[7][i] = (mod - poly[i]) % mod;
    }
    Matrix jump = power(shift, limit / 24, 8);
    long long result = 0LL;
    for (int i = 0; i < 8; i++) {
        result = (result + jump[0][i] * initial[i]) % mod;
    }
    cout << result << "\n";
}
