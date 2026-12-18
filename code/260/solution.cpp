#include <iostream>

constexpr int N = 1000;
bool pair[N + 1][N + 1];
bool fixed[N + 1][N + 1];
bool gaps[N + 1][N + 1];

int main() {
    long long total = 0;
    for (int x = 0; x <= N; ++x) {
        for (int y = x; y <= N; ++y) {
            if (pair[x][y]) continue;
            for (int z = y; z <= N; ++z) {
                // Invariants of moves on one, two or three piles.
                if (pair[x][z] || pair[y][z]) continue;
                if (fixed[x][z - y] || fixed[y][z - x] || fixed[z][y - x]) continue;
                if (gaps[y - x][z - x]) continue;
                total += x + y + z;
                pair[x][y] = pair[x][z] = pair[y][z] = true;
                fixed[x][z - y] = fixed[y][z - x] = fixed[z][y - x] = true;
                gaps[y - x][z - x] = true;
                break;  // Larger z can move to this losing position.
            }
        }
    }
    std::cout << total << '\n';
}
