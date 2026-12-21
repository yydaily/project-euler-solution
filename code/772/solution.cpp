#include <iostream>
#include <vector>
#include <iomanip>

long long solve(int k) {
    std::vector<bool> composite((k+1)/2);
    for (int p = 3; p*p <= k; p += 2)
        if (!composite[p/2])
            for (int j = p*p; j <= k; j += 2*p) composite[j/2] = true;

    long long total = 2;
    while (total <= k) total *= 2;
    for (int p = 3; p <= k; p += 2) {
        if (composite[p/2]) continue;
        long long power = p;
        while (power*p <= k) power *= p;
        total = total*power % 1000000007;
    }
    return total;
}

int main() {
    std::cout << solve(100000000) << '\n';
}
