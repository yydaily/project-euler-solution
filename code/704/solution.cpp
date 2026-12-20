#include <iostream>
#include <vector>

long long solve(long long n) {
    long long total = 0;
    for (long long power = 2; power <= n+1; power *= 2) {
        // Count rows where the low bits permit a borrow at this power.
        total += n+2-power-(n+1)/power;
    }
    return total;
}

int main() {
    std::cout << solve(10000000000000000LL) << '\n';
}
