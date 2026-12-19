#include <cmath>
#include <iostream>
#include <vector>
using namespace std;
using i64 = long long;
constexpr i64 limit = 100000000000000LL;
vector<int> primes{2};

void sieve(int n) {
    vector<bool> composite((n+1)/2);
    for (int p = 3; p <= n; p += 2) {
        if (composite[p/2]) continue;
        primes.push_back(p);
        if (p <= n/p)
            for (int j = p*p/2; j < (int)composite.size(); j += p) composite[j] = true;
    }
}

bool prime(i64 x) {
    if (x < 2) return false;
    for (int p : primes) {
        if (1LL*p*p > x) break;
        if (x % p == 0) return false;
    }
    return true;
}

i64 visit(i64 x, int digits) {
    i64 total = 0, base = 10*x;
    if (prime(x/digits)) {
        for (int d : {1, 3, 7, 9})
            if (base+d < limit && (digits+d)%3 && prime(base+d)) total += base+d;
    }
    // Each longer prefix must be Harshad and leave room for a final digit.
    for (int d = 0; d <= 9; ++d) {
        i64 child = base+d;
        if (10*child >= limit) break;
        if (child % (digits+d) == 0) total += visit(child, digits+d);
    }
    return total;
}

int main() {
    sieve(sqrt(limit-1));
    i64 total = 0;
    for (int x = 1; x <= 9; ++x) total += visit(x, x);
    cout << total << '\n';
}
