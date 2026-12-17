#include <algorithm>
#include <fstream>
#include <iostream>
#include <numeric>
#include <sstream>
#include <string>
#include <vector>

bool special(std::vector<int>& a, int total) {
    std::sort(a.begin(), a.end());
    int small = a.front(), large = 0;
    for (std::size_t k = 1; 2 * k < a.size(); ++k) {
        small += a[k];
        large += a[a.size() - k];
        if (small <= large)
            return false;
    }

    std::vector<char> seen(total + 1);
    seen[0] = true;
    std::vector<int> sums{0};
    for (int x : a) {
        // Extend only the sums that existed before adding x.
        std::size_t count = sums.size();
        for (std::size_t i = 0; i < count; ++i) {
            int next = sums[i] + x;
            if (seen[next])
                return false;
            seen[next] = true;
            sums.push_back(next);
        }
    }
    return true;
}

int main() {
    std::ifstream input("in");
    if (!input)
        input.open("code/105/in");
    if (!input)
        return 1;

    int answer = 0;
    std::string line;
    while (std::getline(input, line)) {
        std::replace(line.begin(), line.end(), ',', ' ');
        std::istringstream row(line);
        std::vector<int> a;
        for (int x; row >> x;)
            a.push_back(x);
        if (a.empty())
            continue;
        int total = std::accumulate(a.begin(), a.end(), 0);
        if (special(a, total))
            answer += total;
    }
    std::cout << answer << '\n';
}
