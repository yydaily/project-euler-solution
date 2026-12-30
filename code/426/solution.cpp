#include <iostream>
#include <vector>

int main() {
    int last = 10000000;
    int inf = 1000000000;
    std::vector<int> stack{inf};
    long long s = 290797, sum = 0;
    for (int i = 0; i <= last + 1; i++) {
        int x = i <= last ? (int) (s % 64) + 1 : inf;
        s = s * s % 50515093;
        // The stack is decreasing. Remove a valley and join its sides.
        while (stack.size() >= 2 && stack.back() <= x) {
            int y = stack.back();
            stack.pop_back();
            int left = stack.back();
            stack.pop_back();
            sum += (long long) y * y;
            x = left == inf || x == inf ? inf : left + x - y;
        }
        stack.push_back(x);
    }
    std::cout << (sum) << '\n';
}
