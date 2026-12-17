#include <iostream>
#include <vector>

long long single_color(int length, int tile) {
    std::vector<long long> recent(tile, 1);
    long long ways = 1;
    for (int n = tile; n <= length; ++n) {
        // The last tile is either grey or a colored tile of length tile.
        ways += recent[n % tile];
        recent[n % tile] = ways;
    }
    return ways - 1; // Exclude the all-grey row.
}

int main() {
    std::cout << single_color(50, 2) + single_color(50, 3) + single_color(50, 4) << '\n';
}
