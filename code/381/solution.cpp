#include <iostream>
#include <vector>
using namespace std;

long long solve(int limit) {
    // Index i represents 2*i + 1.
    vector<bool> composite(limit / 2);
    for (int p = 3; p*p < limit; p += 2)
        if (!composite[p/2])
            for (int i = p*p/2; i < limit/2; i += p) composite[i] = true;

    long long total = 0;
    for (int p = 5; p < limit; p += 2) {
        if (composite[p/2]) continue;
        // 8*S(p) = k*p - 3, with k = 3*p mod 8.
        total += ((3*p % 8)*p - 3) / 8;
    }
    return total;
}

int main() {
    cout << solve(100000000) << '\n';
}
