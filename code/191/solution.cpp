#include <array>
#include <iostream>

int main() {
    // Index by days late (0 or 1) and trailing absences (0, 1 or 2).
    using States = std::array<std::array<long long, 3>, 2>;
    States ways{};
    ways[0][0] = 1;
    for (int day = 0; day < 30; ++day) {
        States next{};
        for (int late = 0; late <= 1; ++late) {
            const auto& row = ways[late];
            long long sum = row[0] + row[1] + row[2];
            next[late][0] += sum;  // On time
            next[late][1] = row[0];
            next[late][2] = row[1];
            if (late == 0) next[1][0] += sum;  // First late day
        }
        ways = next;
    }
    long long total = 0;
    for (const auto& row : ways) total += row[0] + row[1] + row[2];
    std::cout << total << '\n';
}
