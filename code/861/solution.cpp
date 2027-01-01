#include <iostream>
#include <algorithm>
#include <vector>
using Int = long long;
constexpr Int n = 1000000000000LL;
constexpr int r = 1000000;
Int small[r+1], large[r+1];
std::vector<int> primes;

void tables() {
    primes.clear();
    for (int i = 1; i <= r; ++i) {
        small[i] = i-1;
        large[i] = n/i-1;
    }
    for (Int p = 2; p <= r; ++p) {
        if (small[p] == small[p-1]) continue;
        Int prev = small[p-1];
        primes.push_back(p);
        int end = std::min<Int>(r, n/(p*p));
        int mid = std::min<Int>(end, r/p);
        for (int i = 1; i <= mid; ++i) large[i] -= large[i*p]-prev;
        Int q = n/p;
        for (int i = mid+1; i <= end; ++i) large[i] -= small[q/i]-prev;
        for (Int v = r; v >= p*p; --v) small[v] -= small[v/p]-prev;
    }
}

Int count(Int left, int start, int ways) {
    Int total = 0;
    // Count all choices of a final prime of exponent one at once.
    if (4 <= ways*2 && ways*2 <= 20) {
        Int pi = left <= r ? small[left] : large[n/left];
        if (pi > start) total = pi-start;
    }
    for (int i = start; i < (int)primes.size(); ++i) {
        Int p = primes[i];
        if (p*p > left) break;
        Int q = left/p;
        // For p^3 > left only p^2 and p times one larger prime remain.
        if (q < p*p) {
            if (4 <= ways*2 && ways*2 <= 20) ++total;
            if (4 <= ways*4 && ways*4 <= 20) {
                Int pi = q <= r ? small[q] : large[n/q];
                total += pi-i-1;
            }
            continue;
        }
        for (int e = 1; q > 0; ++e, q /= p) {
            int w = ways*(e+e%2);
            if (w > 20) break;
            if (e > 1 && w >= 4) ++total;
            if (w*2 <= 20 && q > p) total += count(q,i+1,w);
        }
    }
    return total;
}

Int solve() {
    tables();
    return count(n,0,1);
}

int main() {
    std::cout << solve() << '\n';
}
