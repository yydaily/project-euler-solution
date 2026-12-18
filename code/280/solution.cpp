#include <iostream>
#include <array>
#include <cmath>
#include <iomanip>

using Values = std::array<double, 25>;
Values memo[1024];
bool ready[1024];

Values expected(int bottom, int top) {
    int key = bottom * 32 + top;
    if (ready[key]) return memo[key];
    Values values{};
    if (top == 31) return values;
    bool carrying = __builtin_popcount(bottom) + __builtin_popcount(top) == 4;
    double rows[25][26]{};
    for (int i = 0; i < 25; ++i) {
        int bit = 1 << (i % 5);
        // Picking up and dropping change the state without taking a step.
        if (!carrying && i >= 20 && (bottom & bit) != 0) {
            rows[i][i] = 1;
            rows[i][25] = expected(bottom ^ bit, top)[i];
        } else if (carrying && i < 5 && (top & bit) == 0) {
            rows[i][i] = 1;
            rows[i][25] = expected(bottom, top | bit)[i];
        } else {
            for (int j = 0; j < 25; ++j) {
                if (std::abs(i / 5 - j / 5) + std::abs(i % 5 - j % 5) == 1) {
                    rows[i][j] = -1;
                    ++rows[i][i];
                }
            }
            rows[i][25] = rows[i][i];
        }
    }

    // Neighbors differ by at most five positions in row-major order.
    for (int i = 0; i < 25; ++i) {
        for (int j = i + 1; j <= i + 5 && j < 25; ++j) {
            double factor = rows[j][i] / rows[i][i];
            for (int k = i + 1; k <= i + 5 && k < 25; ++k)
                rows[j][k] -= factor * rows[i][k];
            rows[j][25] -= factor * rows[i][25];
        }
    }
    for (int i = 24; i >= 0; --i) {
        double v = rows[i][25];
        for (int j = i + 1; j <= i + 5 && j < 25; ++j) v -= rows[i][j] * values[j];
        values[i] = v / rows[i][i];
    }
    ready[key] = true;
    memo[key] = values;
    return values;
}

int main() {
    std::cout << std::fixed << std::setprecision(6) << expected(31, 0)[12] << '\n';
}
