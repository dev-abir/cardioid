#include <SFML/Graphics.hpp>
#include <cmath>
#include <iostream>

int main() {
    const unsigned int WINDOW_W = 1000;
    const unsigned int WINDOW_H = 1000;
    const int NUM_POINTS = 500;
    const float TWO_PI = 2.0f * M_PI;
    const float CIRCLE_RADIUS = 1000.0f;
    const float DAMPING_FACTOR = 0.6f;
    sf::Font font("/usr/share/fonts/truetype/ubuntu/Ubuntu-R.ttf");
    sf::Text text(font);
    // text.setCharacterSize(44);
    text.setFillColor(sf::Color::Red);

    sf::ContextSettings settings;
    settings.antiAliasingLevel = 8;

    sf::RenderWindow window(sf::VideoMode({WINDOW_W, WINDOW_H}),
                            "Cardioid shader (GPU factor+color)",
                            sf::Style::Default, sf::State::Windowed, settings);
    window.setVerticalSyncEnabled(true);
    // window.setIcon()
    // sf::View view(sf::FloatRect({0, 0}, {WINDOW_W, WINDOW_H}));
    // window.setView(view);

    // Vertex array: two verts per line segment
    sf::VertexArray va(sf::PrimitiveType::Lines, NUM_POINTS * 2);

    float angle = 0.1f;
    const float update = (2.0f * M_PI / NUM_POINTS);
    for (int i = 0; i < NUM_POINTS; ++i) {
        // HACK: SFML exposes only few vars like position, texCoord and color
        // through VAOs, so am using position to store angle,
        // later in the shader will use this to actually calculate the position
        va[i].position.x = angle;

        // HACK: store if it's destination point or not
        const float is_pt2 = i % 2 != 0;
        va[i].position.y = is_pt2;

        angle += update;
    }

    // float update = TWO_PI / float(NUM_POINTS);
    // float angle = 0.1f;
    // int idx = 0;
    // for (int i = 0; i < NUM_POINTS; ++i) {
    //     va[idx + 0].position = sf::Vector2f(0.f, 0.f);
    //     va[idx + 0].texCoords = sf::Vector2f(angle, 0.f);  // pt0
    //     va[idx + 1].position = sf::Vector2f(0.f, 0.f);
    //     va[idx + 1].texCoords = sf::Vector2f(angle, 1.f);  // pt1
    //     angle += update;
    //     idx += 2;
    // }

    sf::Shader shader;
    if (!shader.loadFromFile("cardioid.vert", "cardioid.frag")) {
        std::cerr << "Shader compilation failed\n";
        return -1;
    }

    // shader.setUniform("u_mid", sf::Vector2f(WINDOW_W * 0.5f, WINDOW_H *
    // 0.5f));
    shader.setUniform("u_radius", CIRCLE_RADIUS);
    shader.setUniform("u_window",
                      sf::Vector2f(float(WINDOW_W), float(WINDOW_H)));

    sf::Clock clock;

    while (window.isOpen()) {
        while (auto event = window.pollEvent()) {
            if (event->is<sf::Event::Closed>()) window.close();

            if (event->is<sf::Event::KeyPressed>() &&
                event->getIf<sf::Event::KeyPressed>()->code ==
                    sf::Keyboard::Key::Escape)
                window.close();

            if (const auto* resized = event->getIf<sf::Event::Resized>()) {
                // float aspect = float(resized->size.x) /
                // float(resized->size.y);

                // // letterbox: adjust viewport
                // if (aspect > 1.f) {
                //     view.setViewport(sf::FloatRect({(1 - 1 / aspect) / 2.f,
                //     0},
                //                                    {1 / aspect, 1}));
                // } else {
                //     view.setViewport(
                //         sf::FloatRect({0, (1 - aspect) / 2.f}, {1, aspect}));
                // }

                // window.setView(view);

                // also update uniform
                shader.setUniform(
                    "u_window", sf::Vector2f(resized->size.x,
                    resized->size.y));
            }
        }

        float t = clock.getElapsedTime().asSeconds() * DAMPING_FACTOR;
        shader.setUniform("u_time", t);
        text.setString("Factor: " + std::to_string(2.0 * t));

        window.clear(sf::Color::Black);

        sf::RenderStates states;
        states.shader = &shader;
        window.draw(va, states);
        window.draw(text);

        window.display();
    }
}
