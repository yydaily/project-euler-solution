#include <iostream>
#include <algorithm>
#include <cmath>
#include <vector>

using namespace std;
using i64 = long long;

const i64 MOD = 1234567891011LL;
const int BLOCK = 4000000;

// Only needed for the initial fast doubling. Products can exceed 64 bits.
i64 multiply(i64 a, i64 b) {
    i64 result = 0;
    while (b > 0) {
        if (b % 2 == 1)
            result = (result + a) % MOD;
        a = (2 * a) % MOD;
        b /= 2;
    }
    return result;
}

vector<char> sieve(i64 low) {
    i64 high = low + BLOCK;
    int bound = (int) sqrt(high - 1);
    // The base sieve stores odd 2*i+1. Keep full offsets in the interval.
    vector<char> composite((bound + 1) / 2), marked(BLOCK);
    for (i64 n = low; n < 2 && n < high; ++n) marked[n - low] = true;
    for (i64 n = max(4LL, low + (low & 1)); n < high; n += 2) marked[n - low] = true;
    for (int p = 3; p <= bound; p += 2) {
        if (composite[p / 2])
            continue;
        i64 square = (i64) p * p;
        for (i64 j = square; j <= bound; j += 2 * p)
            composite[(int) (j / 2)] = true;
        i64 start = max(square, (low + p - 1) / p * p);
        if (start % 2 == 0) start += p;
        for (i64 j = start; j < high; j += 2 * p)
            marked[(int) (j - low)] = true;
    }
    return marked;
}

i64 solve(i64 low, int needed) {
    i64 a = 0, b = 1;
    i64 bit = 1;
    while (bit <= low / 2)
        bit *= 2;
    for (; bit > 0; bit /= 2) {
        i64 c = multiply(a, (2 * b - a + MOD) % MOD);
        i64 d = (multiply(a, a) + multiply(b, b)) % MOD;
        a = (low & bit) == 0 ? c : d;
        b = (low & bit) == 0 ? d : (c + d) % MOD;
    }
    i64 total = 0;
    while (needed > 0) {
        vector<char> marked = sieve(low);
        for (int i = 0; i < BLOCK; ++i) {
            if (!marked[i]) {
                total = (total + a) % MOD;
                if (--needed == 0)
                    break;
            }
            i64 next = (a + b) % MOD;
            a = b;
            b = next;
        }
        low += BLOCK;
    }
    return total;
}

int main() {
    cout << solve(100000000000001LL, 100000) << '\n';
}
