# Go names to Egg names (PORTING.md, Naming).

module Names
  # CamelCase to snake_case: an acronym run is one word (JSXElement is
  # jsx_element), and JSDoc is one word too, as in tsrs (jsdoc_comment).
  def self.snake(name)
    name.gsub("JSDoc", "Jsdoc")
        .gsub(/([A-Z]+)([A-Z][a-z])/, '\1_\2')
        .gsub(/([a-z0-9])([A-Z])/, '\1_\2')
        .downcase
  end

  # A constant: SCREAMING_SNAKE_CASE.
  def self.screaming(name)
    snake(name).upcase
  end
end
