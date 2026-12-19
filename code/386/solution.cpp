#include <cmath>
#include <iostream>
#include <unordered_map>
#include <vector>
using namespace std;

vector<int> primes;
unordered_map<int, int> piCount;

void sieve(int n) {
    // All later arguments are floor quotients of n, in decreasing order.
    vector<int> values;
    for (int i = 1; i <= n; i = n/(n/i) + 1) {
        values.push_back(n/i);
        piCount[n/i] = n/i - 1;
    }
    for (int p = 2; p*p <= n; ++p) {
        if (piCount.at(p) == piCount.at(p-1)) continue;
        primes.push_back(p);
        for (int x : values) {
            if (x < p*p) break;
            piCount.at(x) -= piCount.at(x/p) - piCount.at(p-1);
        }
    }
}

long long visit(int bound, int first, const vector<int>& poly) {
    // Count every single remaining prime of exponent one in one step.
    int half = poly.size()/2;
    int width = poly[half] + (half ? poly[half-1] : 0);
    long long total = 1LL * (piCount.at(bound) - first) * width;
    for (int i = first; i < (int)primes.size(); ++i) {
        int p = primes[i];
        if (p*p > bound) break;
        int rest = bound/p;
        for (int e = 1; rest; ++e, rest /= p) {
            // Multiply by 1 + x + ... + x^e with a sliding window.
            vector<int> next(poly.size()+e);
            int window = 0;
            for (int j = 0; j < (int)next.size(); ++j) {
                if (j < (int)poly.size()) window += poly[j];
                if (j > e) window -= poly[j-e-1];
                next[j] = window;
            }
            if (e > 1) total += next[next.size()/2];
            if (rest > p) total += visit(rest, i+1, next);
        }
    }
    return total;
}

int main() {
    const int n = 100000000;
    sieve(n);
    cout << 1 + visit(n, 0, {1}) << '\n';
}
