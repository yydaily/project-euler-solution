#include <algorithm>
#include <iomanip>
#include <iostream>
#include <vector>

double win_probability(int target) {
    // Rows are points still needed by Player 1. Player 2 moves next.
    std::vector<double> prev(target + 1), row(target + 1);
    for (int a = 1; a <= target; ++a) {
        for (int b = 1; b <= target; ++b) {
            double best = 0;
            for (int gain = 1; ; gain *= 2) {
                // Eliminate the self-loop where neither player scores.
                double success = gain >= b ? 2.0 : row[b - gain] + prev[b - gain];
                int odds = 2 * gain - 1;
                best = std::max(best, (success + odds * prev[b]) / (odds + 2));
                if (gain >= b) break;
            }
            row[b] = best;
        }
        row.swap(prev);
    }
    // Player 1 takes the opening toss.
    return (prev[target] + row[target]) / 2;
}

int main() {
    std::cout << std::fixed << std::setprecision(8) << win_probability(100) << '\n';
}
