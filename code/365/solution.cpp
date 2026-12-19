#include <iostream>
#include <vector>
using namespace std;
using i64 = long long;

bool oddPrime(int p) {
    for (int d = 3; d * d <= p; d += 2)
        if (p % d == 0) return false;
    return true;
}

int inverse(int x, int p) {
    int r = 1;
    for (int e = p - 2; e > 0; e /= 2) {
        if (e % 2) r = r * x % p;
        x = x * x % p;
    }
    return r;
}

int lucas(i64 n, i64 k, int p) {
    int num = 1, den = 1;
    while (k) {
        int a = n % p, b = k % p;
        if (b > a) return 0;
        for (int j = 1; j <= b; ++j) {
            num = num * (a - j + 1) % p;
            den = den * j % p;
        }
        n /= p;
        k /= p;
    }
    return num * inverse(den, p) % p;
}

int main() {
    vector<int> p, residue;
    for (int q = 1001; q < 5000; q += 2) {
        if (!oddPrime(q)) continue;
        p.push_back(q);
        residue.push_back(lucas(1000000000000000000LL, 1000000000, q));
    }
    int size = p.size();
    vector<vector<int>> inv(size, vector<int>(size)), digit = inv;
    for (int j = 0; j < size; ++j) {
        for (int i = 0; i < j; ++i) {
            inv[i][j] = inverse(p[i], p[j]);
            digit[i][j] = (residue[j] - residue[i] + p[j]) * inv[i][j] % p[j];
        }
    }

    // x = residue[i] + p[i] * (digit[i][j] + p[j] * last).
    i64 total = 0;
    for (int i = 0; i < size; ++i) {
        for (int j = i + 1; j < size; ++j) {
            int a = digit[i][j];
            i64 base = residue[i] + p[i] * a, step = p[i] * p[j];
            for (int k = j + 1; k < size; ++k) {
                int last = (digit[i][k] - a + p[k]) * inv[j][k] % p[k];
                total += base + step * last;
            }
        }
    }
    cout << total << '\n';
}
