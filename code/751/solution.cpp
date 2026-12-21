#include <iostream>
#include <vector>
#include <string>
#include <stdexcept>

std::string solve() {
    using Int = __int128;
    Int prefix = 2, scale = 1, slope = 1, fraction = 0;

    int a = 2, places = 0;
    while (places < 25) {
        slope *= a;
        Int nextFraction = 0;
        int choice = 0;
        for (int k = a; k < 2 * a; ++k) {
            Int base = 10;
            while (base <= k) base *= 10;
            Int den = scale * base;
            // Keep only the scaled fractional part at the left endpoint.
            Int low = a * fraction * base + (a - k) * den + slope * k;

            if (low < den && low + slope > 0) {
                if (choice != 0) throw std::logic_error("Ambiguous prefix");
                choice = k;
                nextFraction = low;
            }
        }
        if (choice == 0) throw std::logic_error("No prefix");
        fraction = nextFraction;
        a = choice;
        for (int k = a; k > 0; k /= 10) {
            prefix *= 10;
            scale *= 10;
            ++places;
        }
        prefix += a;
    }
    while (places-- > 25) prefix /= 10;
    prefix = (prefix + 5) / 10;
    std::string s;
    while (prefix > 0) {
        s.insert(s.begin(), char('0' + prefix % 10));
        prefix /= 10;
    }
    return s.substr(0, 1) + "." + s.substr(1);
}

int main() {
    std::cout << solve() << '\n';
}
