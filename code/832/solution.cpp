#include <iostream>

using Int = long long;
constexpr Int mod = 1000000007;

Int solve(Int n) {
    Int total = 0;
    for (Int size = 1; n > 0; size *= 4) {
        Int k = n < size ? n : size;
        for (Int place = 1; place <= size; place *= 4) {
            Int count = k;
            if (place < size) {
                Int period = 4*place;
                Int tail = k % period;
                count -= k/period*place + (tail < place ? tail : place);
            }
            total = (total + 6*(place % mod)*(count % mod)) % mod;
        }
        n -= k;
    }
    return total;
}

int main() {
    std::cout << solve(1000000000000000000) << '\n';
}
