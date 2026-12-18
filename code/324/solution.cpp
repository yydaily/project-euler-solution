#include <iostream>
#include <vector>

using namespace std;
using i64 = long long;

const int MOD = 100000007;
const int STATES = 512;

void fillLayer(int mask, int above, vector<int>& edges) {
    if (mask == STATES - 1) {
        edges.push_back(above);
        return;
    }
    int bit = (mask + 1) & ~mask;
    fillLayer(mask | bit, above | bit, edges);
    if ((bit & 0b100100100) == 0 && (mask & (bit << 1)) == 0)
        fillLayer(mask | bit | (bit << 1), above, edges);
    if (bit < 64 && (mask & (bit << 3)) == 0)
        fillLayer(mask | bit | (bit << 3), above, edges);
}

vector<i64> initial() {
    vector<vector<int>> edges(STATES);
    for (int i = 0; i < STATES; ++i) fillLayer(i, 0, edges[i]);
    vector<i64> ways(STATES);
    vector<i64> terms(2 * STATES);
    ways[0] = 1;
    for (int t = 0; t < 2 * STATES; ++t) {
        terms[t] = ways[0];
        for (int step = 0; step < 2; ++step) {
            vector<i64> next(STATES);
            for (int i = 0; i < STATES; ++i) {
                if (ways[i] == 0) continue;
                for (int j : edges[i]) next[j] += ways[i];
            }
            for (int i = 0; i < STATES; ++i) ways[i] = next[i] % MOD;
        }
    }
    return terms;
}

i64 inverse(i64 a) {
    i64 value = 1;
    for (int n = MOD - 2; n > 0; n /= 2) {
        if (n % 2 == 1) value = value * a % MOD;
        a = a * a % MOD;
    }
    return value;
}

// Berlekamp-Massey over the prime field.
vector<i64> recurrence(const vector<i64>& terms) {
    vector<i64> c(2 * STATES + 1), old(2 * STATES + 1);
    c[0] = old[0] = 1;
    int order = 0, shift = 1, previous = 0;
    i64 last = 1;
    for (int i = 0; i < 2 * STATES; ++i) {
        i64 error = terms[i];
        for (int j = 1; j <= order; ++j) error = (error + c[j] * terms[i - j]) % MOD;
        if (error != 0) {
            auto saved = c;
            i64 factor = error * inverse(last) % MOD;
            for (int j = 0; j <= previous; ++j) {
                c[j + shift] = (c[j + shift] + MOD - factor * old[j] % MOD) % MOD;
            }
            if (2 * order <= i) {
                previous = order;
                order = i + 1 - order;
                old = saved;
                last = error;
                shift = 0;
            }
        }
        ++shift;
    }
    vector<i64> coeff(order);
    for (int i = 0; i < order; ++i) coeff[i] = (MOD - c[i + 1]) % MOD;
    return coeff;
}

vector<i64> multiply(const vector<i64>& a, const vector<i64>& b, const vector<i64>& coeff) {
    int d = (int) coeff.size();
    vector<i64> c(2 * d - 1);
    for (int i = 0; i < d; ++i)
        for (int j = 0; j < d; ++j) c[i + j] += a[i] * b[j];
    for (int i = 2 * d - 2; i >= d; --i) {
        i64 x = c[i] % MOD;
        for (int j = 0; j < d; ++j) c[i - 1 - j] += x * coeff[j];
    }
    c.resize(d);
    for (int i = 0; i < d; ++i) c[i] %= MOD;
    return c;
}

i64 solve(int exponent) {
    auto terms = initial();
    auto coeff = recurrence(terms);
    // Index in the even-height sequence is 5 * 10^(exponent-1).
    vector<i64> poly(coeff.size());
    poly[5] = 1;
    for (int i = 1; i < exponent; ++i) {
        auto square = multiply(poly, poly, coeff);
        auto fourth = multiply(square, square, coeff);
        auto eighth = multiply(fourth, fourth, coeff);
        poly = multiply(eighth, square, coeff);
    }
    i64 result = 0;
    for (int i = 0; i < (int) coeff.size(); ++i) result += poly[i] * terms[i];
    return result % MOD;
}

int main() {
    cout << solve(10000) << '\n';
}
