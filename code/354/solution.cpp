#include <iostream>
#include <cmath>
#include <vector>

using namespace std;
using i64 = long long;

i64 countForms(i64 bound, const vector<int>& primes, const vector<int>& prefix) {
    i64 total = 0;
    int size = primes.size();
    // Split-prime exponents (2, 2, 1), with the squared primes ordered.
    for (int i = 0; i < size; ++i) {
        i64 p = primes[i];
        if (p * p * p * p > bound) break;
        for (int j = i + 1; j < size; ++j) {
            i64 q = primes[j];
            i64 rest = bound / (p * p) / (q * q);
            if (rest < 7) break;
            for (int t : primes) {
                if (t > rest) break;
                if (t != p && t != q) total += prefix[(int) (rest / t)];
            }
        }
    }

    // The remaining feasible exponent pairs are (12, 1) and (7, 2).
    for (int e = 1; e <= 2; ++e) {
        int a = e == 1 ? 12 : 7;
        for (int p : primes) {
            i64 rest = bound;
            for (int i = 0; i < a; ++i) rest /= p;
            if (rest == 0) break;
            for (int q : primes) {
                i64 m = e == 1 ? q : 1LL * q * q;
                if (m > rest) break;
                if (q != p) total += prefix[(int) (rest / m)];
            }
        }
    }
    return total;
}

i64 solve() {
    const i64 limit = 500000000000LL;
    const i64 bound = (i64) (limit / sqrt(3.0));
    int top = (int) (bound / (7 * 7 * 13 * 13));
    vector<bool> composite(top + 1);
    for (int p = 2; p <= top / p; ++p) {
        if (composite[p]) continue;
        for (int j = p * p; j <= top; j += p) composite[j] = true;
    }
    vector<int> primes;
    for (int p = 7; p <= top; p += 3) {
        if (!composite[p]) primes.push_back(p);
    }
    int cap = top / 19;
    vector<int> prefix(cap + 1);
    for (int p : primes) {
        if (p > cap) break;
        for (int j = p; j <= cap; j += p) prefix[j] = 1;
    }
    for (int i = 1; i <= cap; ++i) prefix[i] = prefix[i - 1] + 1 - prefix[i];
    return countForms(bound, primes, prefix) + countForms(limit / 3, primes, prefix);
}

int main() {
    cout << solve() << '\n';
}
