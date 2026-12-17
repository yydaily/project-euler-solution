#include <iostream>

int bouncy_end(int n) {
    int place = 1;
    while (place <= n / 10)
        place *= 10;
    int prev = n / place;
    bool up = false, down = false;
    for (place /= 10; place; place /= 10) {
        int digit = n / place % 10;
        up |= digit > prev;
        down |= digit < prev;
        if (up && down)
            return n - n % place + place - 1;
        prev = digit;
    }
    return 0;
}

int main() {
    int n = 1, non_bouncy = 0;
    while (true) {
        int end = bouncy_end(n);
        if (!end) {
            ++non_bouncy;
            ++n;
            continue;
        }
        // The non-bouncy count stays constant throughout [n, end].
        int target = 100 * non_bouncy;
        if (n <= target && target <= end) {
            std::cout << target << '\n';
            return 0;
        }
        n = end + 1;
    }
}
