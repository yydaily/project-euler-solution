#include <array>
#include <iomanip>
#include <iostream>
#include <map>
#include <numeric>

using State = std::array<int, 4>;  // Counts of A2, A3, A4 and A5.
std::map<State, double> memo;

double expected(const State& sheets) {
    if (sheets == State{0, 0, 0, 1}) return 0;  // Exclude the last batch.
    if (auto it = memo.find(sheets); it != memo.end()) return it->second;
    int total = std::accumulate(sheets.begin(), sheets.end(), 0);
    double result = total == 1 ? 1.0 : 0.0;
    for (int i = 0; i < 4; ++i) {
        if (!sheets[i]) continue;
        State next = sheets;
        --next[i];
        for (int j = i + 1; j < 4; ++j) ++next[j];
        result += double(sheets[i]) / total * expected(next);
    }
    return memo[sheets] = result;
}

int main() {
    std::cout << std::fixed << std::setprecision(6) << expected({1, 1, 1, 1}) << '\n';
}
