#include <iomanip>
#include <iostream>
#include <numeric>
#include <vector>

std::vector<long long> distribution(int dice, int sides) {
    std::vector<long long> ways{1};
    for (int i = 0; i < dice; ++i) {
        std::vector<long long> next(ways.size() + sides);
        for (std::size_t score = 0; score < ways.size(); ++score)
            for (int face = 1; face <= sides; ++face)
                next[score + face] += ways[score];
        ways.swap(next);
    }
    return ways;
}

int main() {
    auto peter = distribution(9, 4);
    auto colin = distribution(6, 6);
    long long wins = 0, lower = 0;
    for (std::size_t s = 0; s < peter.size(); ++s) {
        wins += peter[s] * lower;  // Add equal scores only after counting wins.
        lower += colin[s];
    }
    long long total = std::accumulate(peter.begin(), peter.end(), 0LL) * lower;
    std::cout << std::fixed << std::setprecision(7) << double(wins) / total << '\n';
}
