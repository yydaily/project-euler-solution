#include <iostream>
#include <iomanip>
#include <cmath>
#include <algorithm>
#include <stdexcept>
#include <vector>

using namespace std;

struct Corner {
    double gain = 0, loss = 0, saving = 0;
    int width = 0, height = 0;
};

Corner bestCorner(double ratio, int side) {
    int limit = min(side, (int) (2 * ratio));
    vector<Corner> dp(limit + 1);
    Corner best;
    for (int y = 1; y <= limit; ++y) {
        for (int z = 0; z < y; ++z) {
            int dy = y - z;
            double mean = (y + z) / 2.0;
            double slope = ratio - mean;
            if (slope <= 0) break;
            // The gain is concave in dx. Test both adjacent integers.
            int x = (int) (dy * slope / sqrt(mean * (2 * ratio - mean)));
            for (int dx = x; dx <= x + 1; ++dx) {
                double saved = dx + dy - hypot(dx, dy);
                double gain = dp[z].gain + ratio * saved - mean * dx;
                if (gain > dp[y].gain) {
                    dp[y].gain = gain;
                    dp[y].width = dp[z].width + dx;
                    dp[y].height = y;
                    dp[y].loss = dp[z].loss + mean * dx;
                    dp[y].saving = dp[z].saving + saved;
                }
            }
        }
        if (dp[y].gain > best.gain) best = dp[y];
    }
    return best;
}

double solve(int side) {
    double ratio = side / 4.0;
    while (true) {
        Corner c = bestCorner(ratio, side);
        if (2 * max(c.width, c.height) > side) throw logic_error("Overlapping corners");
        double updated = (side * side - 4 * c.loss) / (4 * (side - c.saving));
        if (abs(updated - ratio) < 1e-12) return updated;
        ratio = updated;
    }
}

int main() {
    cout << fixed << setprecision(8) << solve(500) << '\n';
}
