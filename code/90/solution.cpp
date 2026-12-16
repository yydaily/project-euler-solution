#include <bitset>
#include <iostream>
#include <vector>

bool displays_squares(int a, int b) {
    for (int i = 1; i <= 9; ++i) {
        int tens = 1 << (i * i / 10);
        int units = 1 << (i * i % 10);
        if (!((a & tens) && (b & units)) && !((b & tens) && (a & units)))
            return false;
    }
    return true;
}

int main() {
    constexpr int reversible = (1 << 6) | (1 << 9);
    std::vector<int> cubes;
    for (int mask = 0; mask < (1 << 10); ++mask) {
        if (std::bitset<10>(mask).count() != 6)
            continue;
        // Keep one entry per original labeling, even if display masks coincide.
        cubes.push_back((mask & reversible) ? mask | reversible : mask);
    }

    int total = 0;
    for (std::size_t i = 0; i < cubes.size(); ++i)
        for (std::size_t j = i; j < cubes.size(); ++j)
            if (displays_squares(cubes[i], cubes[j]))
                ++total;
    std::cout << total << '\n';
}
