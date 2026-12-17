#include <iostream>
#include <vector>

int main() {
    constexpr int limit = 50000000;
    // Index i represents the odd number 2i + 1.
    std::vector<bool> composite(limit / 2);
    for (int p = 3; p * p < limit; p += 2)
        if (!composite[p / 2])
            for (int i = p * p / 2; i < limit / 2; i += p)
                composite[i] = true;

    int count = 2; // 4 and 16
    for (int p = 3; p < limit; p += 2) {
        if (composite[p / 2])
            continue;
        if (p % 4 == 3)
            ++count;
        if (4 * p < limit)
            ++count;
        if (16 * p < limit)
            ++count;
    }
    std::cout << count << '\n';
}
