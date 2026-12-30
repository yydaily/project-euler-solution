#include <cmath>
#include <iomanip>
#include <iostream>
#include <unordered_map>
#include <vector>
using namespace std;
using i64 = long long;
constexpr int limit = 2000000;
vector<int> prefix(limit+1, 1);
unordered_map<i64, i64> memo;

void sieve() {
    vector<bool> composite(limit+1);
    prefix[0] = 0;
    for (i64 p = 2; p <= limit; ++p) {
        if (composite[p]) continue;
        for (i64 i = p; i <= limit; i += p) {
            prefix[i] = -prefix[i];
            composite[i] = true;
        }
        for (i64 i = p*p; i <= limit; i += p*p) prefix[i] = 0;
    }
    for (int i = 1; i <= limit; ++i) prefix[i] += prefix[i-1];
}

i64 mertens(i64 x) {
    if (x <= limit) return prefix[x];
    if (auto it = memo.find(x); it != memo.end()) return it->second;
    // Split d*i <= x at the square root and subtract the overlap.
    int r = (int) sqrt((double) x);
    i64 result = 1 - x + 1LL * r * prefix[r];
    for (int i = 2; i <= r; ++i) {
        i64 q = x / i;
        i64 value = q <= limit ? prefix[q] : mertens(q);
        result -= value + q * (prefix[i] - prefix[i - 1]);
    }
    return memo[x] = result;
}

int main() {
    sieve();
    constexpr i64 n = 10000000000LL;
    __int128 total = 0;
    i64 previous = 0;
    // Sum mu(d) times the number of nonzero points divisible by d.
    for (i64 left = 1, right; left <= n; left = right+1) {
        i64 q = n / left;
        right = n / q;
        i64 current = mertens(right);
        __int128 side = q+1;
        total += (current-previous) * (side*side*side - 1);
        previous = current;
    }
    i64 last = total % 1000000000;
    while (total >= 1000000000) total /= 10;
    cout << (i64)total << setfill('0') << setw(9) << last << '\n';
}
